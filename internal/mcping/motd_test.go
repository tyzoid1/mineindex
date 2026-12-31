package mcping

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestParseAddress(t *testing.T) {
	cases := []struct {
		in       string
		host     string
		port     int
		explicit bool
		ok       bool
	}{
		{"play.funtime.su", "play.funtime.su", 0, false, true},
		{"mc.example.com:25566", "mc.example.com", 25566, true, true},
		{"minecraft://Play.Hypixel.Net/", "play.hypixel.net", 0, false, true},
		{"127.0.0.1:19132", "127.0.0.1", 19132, true, true},
		{"invalid", "", 0, false, false},
		{"bad host name", "", 0, false, false},
	}
	for _, tc := range cases {
		h, p, exp, ok := ParseAddress(tc.in)
		if ok != tc.ok || h != tc.host || p != tc.port || exp != tc.explicit {
			t.Errorf("ParseAddress(%q) = (%q, %d, %v, %v), want (%q, %d, %v, %v)",
				tc.in, h, p, exp, ok, tc.host, tc.port, tc.explicit, tc.ok)
		}
	}
}

func TestLegacyAndJSONMOTD(t *testing.T) {
	plain, safe := LegacyToPlainAndHTML("§a§lFunTime §r- <script>alert(1)</script> §x§f§f§0§0§8§8VIP")
	if !strings.Contains(plain, "FunTime") || !strings.Contains(plain, "VIP") {
		t.Fatalf("unexpected plain MOTD: %q", plain)
	}
	if strings.Contains(safe, "<script>") {
		t.Fatalf("XSS leaked into MOTD HTML: %q", safe)
	}
	if !strings.Contains(safe, "&lt;script&gt;") || !strings.Contains(safe, "#ff0088") {
		t.Fatalf("expected escaped script and hex color, got: %q", safe)
	}

	raw := json.RawMessage(`{"text":"","extra":[{"text":"Hello ","color":"green","bold":true},{"text":"World","color":"#00e5ff"}]}`)
	jp, jh := ParseDescription(raw)
	if jp != "Hello World" {
		t.Fatalf("unexpected JSON plain: %q", jp)
	}
	if !strings.Contains(jh, "font-weight:700") || !strings.Contains(jh, "#00e5ff") {
		t.Fatalf("unexpected JSON HTML: %q", jh)
	}
}
