package mcping

import (
	"context"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Result holds normalized live ping output for Java or Bedrock servers.
type Result struct {
	Address       string    `json:"address"`
	Host          string    `json:"host"`
	Port          int       `json:"port"`
	ConnectHost   string    `json:"connectHost"`
	ConnectPort   int       `json:"connectPort"`
	ResolvedIP    string    `json:"resolvedIp"`
	SRVUsed       bool      `json:"srvUsed"`
	Edition       string    `json:"edition"` // java | bedrock
	Online        bool      `json:"online"`
	PlayersOnline int       `json:"playersOnline"`
	PlayersMax    int       `json:"playersMax"`
	SamplePlayers int       `json:"samplePlayers"`
	Version       string    `json:"version"`
	Protocol      int       `json:"protocol"`
	MOTD          string    `json:"motd"`
	MOTDHTML      string    `json:"motdHtml"`
	Favicon       string    `json:"favicon,omitempty"`
	FaviconHash   string    `json:"faviconHash,omitempty"`
	LatencyMs     int       `json:"latencyMs"`
	Modded        bool      `json:"modded"`
	ModCount      int       `json:"modCount"`
	CheckedAt     time.Time `json:"checkedAt"`
	Error         string    `json:"error,omitempty"`
}

// ParseAddress parses user-supplied server addresses like "mc.example.com", "mc.example.com:25566", or "[::1]:25565".
func ParseAddress(raw string) (host string, port int, explicitPort bool, ok bool) {
	s := strings.TrimSpace(strings.ToLower(raw))
	s = strings.TrimPrefix(s, "minecraft://")
	s = strings.TrimPrefix(s, "https://")
	s = strings.TrimPrefix(s, "http://")
	s = strings.TrimSuffix(s, "/")
	if idx := strings.IndexAny(s, "/?# "); idx != -1 {
		s = s[:idx]
	}
	if s == "" || len(s) > 253 {
		return "", 0, false, false
	}
	if h, p, err := net.SplitHostPort(s); err == nil {
		pi, err := strconv.Atoi(p)
		if err != nil || pi <= 0 || pi > 65535 || h == "" {
			return "", 0, false, false
		}
		return strings.TrimSuffix(h, "."), pi, true, true
	}
	s = strings.TrimSuffix(s, ".")
	if strings.Contains(s, " ") || (!strings.Contains(s, ".") && net.ParseIP(s) == nil) {
		return "", 0, false, false
	}
	return s, 0, false, true
}

// FormatAddress formats host and port, hiding the default port.
func FormatAddress(host string, port, defaultPort int) string {
	host = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), ".")
	if port <= 0 || port == defaultPort {
		return host
	}
	return net.JoinHostPort(host, strconv.Itoa(port))
}

// Ping checks a Minecraft server immediately. If edition is "auto", tries Java first (or Bedrock if port 19132) then falls back.
func Ping(ctx context.Context, rawAddr string, edition string, timeout time.Duration) Result {
	if timeout <= 0 {
		timeout = 4 * time.Second
	}
	host, port, explicitPort, ok := ParseAddress(rawAddr)
	if !ok {
		return Result{
			Address:   rawAddr,
			Edition:   edition,
			CheckedAt: time.Now().UTC(),
			Error:     "некорректный адрес сервера",
		}
	}

	ed := strings.ToLower(strings.TrimSpace(edition))
	switch ed {
	case "bedrock", "pe":
		return PingBedrock(ctx, host, port, timeout)
	case "java":
		return PingJava(ctx, host, port, explicitPort, timeout)
	default:
		if port == defaultBedrockPort {
			if r := PingBedrock(ctx, host, port, timeout); r.Online {
				return r
			}
		}
		jr := PingJava(ctx, host, port, explicitPort, timeout)
		if jr.Online {
			return jr
		}
		// Quick fallback to Bedrock when no explicit Java port was set
		if !explicitPort || port == defaultBedrockPort {
			if br := PingBedrock(ctx, host, port, minDuration(timeout, 2500*time.Millisecond)); br.Online {
				return br
			}
		}
		return jr
	}
}

// --- Lightweight in-memory DNS & SRV cache (prevents DNS throttling during mass polling) ---

type srvEntry struct {
	host    string
	port    int
	ok      bool
	expires time.Time
}

type ipEntry struct {
	ips     []string
	expires time.Time
}

var (
	dnsMu    sync.RWMutex
	srvCache = make(map[string]srvEntry)
	ipCache  = make(map[string]ipEntry)
)

const dnsCacheTTL = 10 * time.Minute

func cachedSRVLookup(ctx context.Context, host string) (string, int, bool) {
	now := time.Now()
	dnsMu.RLock()
	if e, exists := srvCache[host]; exists && now.Before(e.expires) {
		dnsMu.RUnlock()
		return e.host, e.port, e.ok
	}
	dnsMu.RUnlock()

	lctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	_, srvs, err := net.DefaultResolver.LookupSRV(lctx, "minecraft", "tcp", host)
	entry := srvEntry{ok: false, expires: now.Add(dnsCacheTTL)}
	if err == nil && len(srvs) > 0 {
		target := strings.TrimSuffix(strings.ToLower(srvs[0].Target), ".")
		if target != "" && srvs[0].Port > 0 {
			entry.host = target
			entry.port = int(srvs[0].Port)
			entry.ok = true
		}
	}

	dnsMu.Lock()
	srvCache[host] = entry
	dnsMu.Unlock()
	return entry.host, entry.port, entry.ok
}

func cachedIPLookup(ctx context.Context, host string) ([]string, error) {
	now := time.Now()
	dnsMu.RLock()
	if e, exists := ipCache[host]; exists && now.Before(e.expires) {
		dnsMu.RUnlock()
		return e.ips, nil
	}
	dnsMu.RUnlock()

	lctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	addrs, err := net.DefaultResolver.LookupIPAddr(lctx, host)
	if err != nil {
		return nil, err
	}
	// Prefer IPv4 first for broad MC server compatibility
	var v4, v6 []string
	for _, a := range addrs {
		if a.IP.To4() != nil {
			v4 = append(v4, a.IP.String())
		} else {
			v6 = append(v6, a.IP.String())
		}
	}
	ips := append(v4, v6...)
	dnsMu.Lock()
	ipCache[host] = ipEntry{ips: ips, expires: now.Add(dnsCacheTTL)}
	dnsMu.Unlock()
	return ips, nil
}
