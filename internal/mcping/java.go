package mcping

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"
)

const (
	defaultJavaPort = 25565
	maxPacketSize   = 2 * 1024 * 1024 // 2 MiB guard
)

type javaStatusResponse struct {
	Version struct {
		Name     string `json:"name"`
		Protocol int    `json:"protocol"`
	} `json:"version"`
	Players struct {
		Max    int `json:"max"`
		Online int `json:"online"`
		Sample []struct {
			Name string `json:"name"`
			ID   string `json:"id"`
		} `json:"sample"`
	} `json:"players"`
	Description json.RawMessage `json:"description"`
	Favicon     string          `json:"favicon"`
	ModInfo     *struct {
		Type    string `json:"type"`
		ModList []struct {
			ModID string `json:"modid"`
		} `json:"modList"`
	} `json:"modinfo"`
	ForgeData *struct {
		Mods []struct {
			ModID string `json:"modId"`
		} `json:"mods"`
	} `json:"forgeData"`
}

func writeVarInt(buf *bytes.Buffer, value int32) {
	u := uint32(value)
	for {
		if (u & ^uint32(0x7F)) == 0 {
			buf.WriteByte(byte(u))
			return
		}
		buf.WriteByte(byte((u & 0x7F) | 0x80))
		u >>= 7
	}
}

func readVarInt(r io.Reader) (int32, error) {
	var numRead int
	var result int32
	var b [1]byte
	for {
		if _, err := io.ReadFull(r, b[:]); err != nil {
			return 0, err
		}
		val := int32(b[0] & 0x7F)
		result |= val << (7 * numRead)
		numRead++
		if numRead > 5 {
			return 0, errors.New("varint too big")
		}
		if (b[0] & 0x80) == 0 {
			break
		}
	}
	return result, nil
}

func writePacket(w io.Writer, packetID int32, payload []byte) error {
	var body bytes.Buffer
	writeVarInt(&body, packetID)
	body.Write(payload)

	var frame bytes.Buffer
	writeVarInt(&frame, int32(body.Len()))
	frame.Write(body.Bytes())
	_, err := w.Write(frame.Bytes())
	return err
}

func writeMCString(buf *bytes.Buffer, s string) {
	writeVarInt(buf, int32(len(s)))
	buf.WriteString(s)
}

func readMCString(r io.Reader) (string, error) {
	length, err := readVarInt(r)
	if err != nil {
		return "", err
	}
	if length < 0 || length > maxPacketSize {
		return "", fmt.Errorf("invalid string length: %d", length)
	}
	data := make([]byte, length)
	if _, err := io.ReadFull(r, data); err != nil {
		return "", err
	}
	return string(data), nil
}

// ResolveJavaTarget checks _minecraft._tcp SRV record when no explicit port was given.
func ResolveJavaTarget(ctx context.Context, host string, port int, explicitPort bool) (connectHost string, connectPort int, resolvedIP string, srvUsed bool) {
	connectHost = host
	connectPort = port
	if connectPort <= 0 {
		connectPort = defaultJavaPort
	}

	if !explicitPort && net.ParseIP(host) == nil {
		if targetHost, targetPort, ok := cachedSRVLookup(ctx, host); ok {
			connectHost = targetHost
			connectPort = targetPort
			srvUsed = true
		}
	}

	if ip := net.ParseIP(connectHost); ip != nil {
		return connectHost, connectPort, ip.String(), srvUsed
	}
	if ips, err := cachedIPLookup(ctx, connectHost); err == nil && len(ips) > 0 {
		resolvedIP = ips[0]
	}
	return connectHost, connectPort, resolvedIP, srvUsed
}

// PingJava performs a native Java Edition Server List Ping (protocol 765 / 1.20.4+ compatible with 1.7–26.x).
func PingJava(ctx context.Context, rawHost string, port int, explicitPort bool, timeout time.Duration) Result {
	start := time.Now()
	host := strings.TrimSpace(strings.ToLower(rawHost))
	res := Result{
		Address:   FormatAddress(host, port, defaultJavaPort),
		Host:      host,
		Port:      port,
		Edition:   "java",
		CheckedAt: time.Now().UTC(),
	}
	if res.Port <= 0 {
		res.Port = defaultJavaPort
	}

	connectHost, connectPort, resolvedIP, srvUsed := ResolveJavaTarget(ctx, host, res.Port, explicitPort)
	res.ConnectHost = connectHost
	res.ConnectPort = connectPort
	res.ResolvedIP = resolvedIP
	res.SRVUsed = srvUsed

	dialer := net.Dialer{Timeout: timeout}
	target := net.JoinHostPort(connectHost, strconv.Itoa(connectPort))
	if resolvedIP != "" {
		// Dial resolved IP directly to avoid double DNS lookup while keeping original hostname in handshake.
		target = net.JoinHostPort(resolvedIP, strconv.Itoa(connectPort))
	}

	conn, err := dialer.DialContext(ctx, "tcp", target)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	defer conn.Close()

	_ = conn.SetDeadline(time.Now().Add(timeout))
	handshakeStart := time.Now()

	// Handshake packet (0x00, state=1 status)
	var hs bytes.Buffer
	writeVarInt(&hs, 767) // 1.21 protocol; accepted by 1.7–26.x servers for status query
	writeMCString(&hs, connectHost)
	_ = binary.Write(&hs, binary.BigEndian, uint16(connectPort))
	writeVarInt(&hs, 1) // next state: status
	if err := writePacket(conn, 0x00, hs.Bytes()); err != nil {
		res.Error = err.Error()
		return res
	}

	// Status request packet (0x00, empty)
	if err := writePacket(conn, 0x00, nil); err != nil {
		res.Error = err.Error()
		return res
	}

	// Read status response packet
	pktLen, err := readVarInt(conn)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	if pktLen <= 0 || pktLen > maxPacketSize {
		res.Error = fmt.Sprintf("invalid status packet length: %d", pktLen)
		return res
	}
	pktBody := make([]byte, pktLen)
	if _, err := io.ReadFull(conn, pktBody); err != nil {
		res.Error = err.Error()
		return res
	}
	br := bytes.NewReader(pktBody)
	pktID, err := readVarInt(br)
	if err != nil || pktID != 0x00 {
		res.Error = "unexpected status packet id"
		return res
	}
	jsonPayload, err := readMCString(br)
	if err != nil {
		res.Error = err.Error()
		return res
	}

	var status javaStatusResponse
	if err := json.Unmarshal([]byte(jsonPayload), &status); err != nil {
		res.Error = "invalid status json: " + err.Error()
		return res
	}

	// Measure true RTT using Ping packet (0x01)
	pingStart := time.Now()
	var pingPayload [8]byte
	binary.BigEndian.PutUint64(pingPayload[:], uint64(pingStart.UnixMilli()))
	latencyMs := int(time.Since(handshakeStart).Milliseconds())
	if err := writePacket(conn, 0x01, pingPayload[:]); err == nil {
		_ = conn.SetReadDeadline(time.Now().Add(minDuration(timeout, 2*time.Second)))
		if pongLen, err := readVarInt(conn); err == nil && pongLen > 0 && pongLen <= 64 {
			pongBuf := make([]byte, pongLen)
			if _, err := io.ReadFull(conn, pongBuf); err == nil {
				if id, err := readVarInt(bytes.NewReader(pongBuf)); err == nil && id == 0x01 {
					latencyMs = int(time.Since(pingStart).Milliseconds())
				}
			}
		}
	}
	if latencyMs <= 0 {
		latencyMs = int(time.Since(start).Milliseconds())
	}

	motdPlain, motdHTML := ParseDescription(status.Description)
	verClean, _ := LegacyToPlainAndHTML(status.Version.Name)
	res.Online = true
	res.PlayersOnline = status.Players.Online
	res.PlayersMax = status.Players.Max
	res.Version = strings.TrimSpace(verClean)
	res.Protocol = status.Version.Protocol
	res.MOTD = motdPlain
	res.MOTDHTML = motdHTML
	res.LatencyMs = latencyMs
	res.SamplePlayers = len(status.Players.Sample)

	if strings.HasPrefix(status.Favicon, "data:image/png;base64,") {
		res.Favicon = status.Favicon
		sum := sha256.Sum256([]byte(status.Favicon))
		res.FaviconHash = hex.EncodeToString(sum[:8])
	}

	if status.ModInfo != nil && len(status.ModInfo.ModList) > 0 {
		res.Modded = true
		res.ModCount = len(status.ModInfo.ModList)
	} else if status.ForgeData != nil && len(status.ForgeData.Mods) > 0 {
		res.Modded = true
		res.ModCount = len(status.ForgeData.Mods)
	}

	// Capture server IP from connection if lookup didn't fill it
	if res.ResolvedIP == "" {
		if addr, ok := conn.RemoteAddr().(*net.TCPAddr); ok {
			res.ResolvedIP = addr.IP.String()
		}
	}
	return res
}

func minDuration(a, b time.Duration) time.Duration {
	if a < b {
		return a
	}
	return b
}
