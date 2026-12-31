package mcping

import (
	"bytes"
	"context"
	"encoding/binary"
	"net"
	"strconv"
	"strings"
	"time"
)

const defaultBedrockPort = 19132

var raknetMagic = []byte{
	0x00, 0xff, 0xff, 0x00, 0xfe, 0xfe, 0xfe, 0xfe,
	0xfd, 0xfd, 0xfd, 0xfd, 0x12, 0x34, 0x56, 0x78,
}

// PingBedrock performs a RakNet Unconnected Ping (0x01 over UDP) to a Bedrock Edition server.
func PingBedrock(ctx context.Context, rawHost string, port int, timeout time.Duration) Result {
	host := strings.TrimSpace(strings.ToLower(rawHost))
	if port <= 0 {
		port = defaultBedrockPort
	}
	res := Result{
		Address:     FormatAddress(host, port, defaultBedrockPort),
		Host:        host,
		Port:        port,
		ConnectHost: host,
		ConnectPort: port,
		Edition:     "bedrock",
		CheckedAt:   time.Now().UTC(),
	}

	resolvedIP := host
	if net.ParseIP(host) == nil {
		ips, err := cachedIPLookup(ctx, host)
		if err != nil || len(ips) == 0 {
			if err != nil {
				res.Error = err.Error()
			} else {
				res.Error = "dns lookup returned no addresses"
			}
			return res
		}
		resolvedIP = ips[0]
	}
	res.ResolvedIP = resolvedIP

	dialer := net.Dialer{Timeout: timeout}
	conn, err := dialer.DialContext(ctx, "udp", net.JoinHostPort(resolvedIP, strconv.Itoa(port)))
	if err != nil {
		res.Error = err.Error()
		return res
	}
	defer conn.Close()

	_ = conn.SetDeadline(time.Now().Add(timeout))

	// Unconnected Ping packet: 0x01 + timestamp(8) + magic(16) + clientGUID(8)
	var pkt bytes.Buffer
	pkt.WriteByte(0x01)
	_ = binary.Write(&pkt, binary.BigEndian, time.Now().UnixMilli())
	pkt.Write(raknetMagic)
	_ = binary.Write(&pkt, binary.BigEndian, uint64(0x123456789abcdef0))

	pingStart := time.Now()
	if _, err := conn.Write(pkt.Bytes()); err != nil {
		res.Error = err.Error()
		return res
	}

	buf := make([]byte, 4096)
	n, err := conn.Read(buf)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	latencyMs := int(time.Since(pingStart).Milliseconds())

	// Expected: 0x1c (Unconnected Pong) + time(8) + serverGUID(8) + magic(16) + stringLen(2) + string
	if n < 35 || buf[0] != 0x1c {
		res.Error = "unexpected bedrock pong response"
		return res
	}
	strLen := int(binary.BigEndian.Uint16(buf[33:35]))
	if 35+strLen > n {
		strLen = n - 35
	}
	payload := string(buf[35 : 35+strLen])
	// Format: Edition;MOTD1;Protocol;Version;Online;Max;ServerID;MOTD2;GameMode;...
	parts := strings.Split(payload, ";")
	if len(parts) < 6 {
		res.Error = "malformed bedrock status string"
		return res
	}

	motdRaw := parts[1]
	if len(parts) >= 8 && strings.TrimSpace(parts[7]) != "" {
		motdRaw += " — " + parts[7]
	}
	plain, safeHTML := LegacyToPlainAndHTML(motdRaw)

	protocol, _ := strconv.Atoi(parts[2])
	online, _ := strconv.Atoi(parts[4])
	maxPlayers, _ := strconv.Atoi(parts[5])

	res.Online = true
	res.PlayersOnline = online
	res.PlayersMax = maxPlayers
	res.Protocol = protocol
	res.Version = strings.TrimSpace(parts[3])
	res.MOTD = plain
	res.MOTDHTML = safeHTML
	res.LatencyMs = latencyMs
	return res
}
