package mcping

import (
	"bytes"
	"encoding/json"
	"html"
	"strings"
)

var mcColorHex = map[rune]string{
	'0': "#1e293b",
	'1': "#2563eb",
	'2': "#16a34a",
	'3': "#0891b2",
	'4': "#dc2626",
	'5': "#9333ea",
	'6': "#d97706",
	'7': "#94a3b8",
	'8': "#64748b",
	'9': "#3b82f6",
	'a': "#22c55e",
	'b': "#06b6d4",
	'c': "#ef4444",
	'd': "#ec4899",
	'e': "#eab308",
	'f': "#f8fafc",
}

var namedColors = map[string]string{
	"black":        "#1e293b",
	"dark_blue":    "#2563eb",
	"dark_green":   "#16a34a",
	"dark_aqua":    "#0891b2",
	"dark_red":     "#dc2626",
	"dark_purple":  "#9333ea",
	"gold":         "#d97706",
	"gray":         "#94a3b8",
	"dark_gray":    "#64748b",
	"blue":         "#3b82f6",
	"green":        "#22c55e",
	"aqua":         "#06b6d4",
	"red":          "#ef4444",
	"light_purple": "#ec4899",
	"yellow":       "#eab308",
	"white":        "#f8fafc",
}

// ParseDescription converts Java SLP description (string or JSON chat component) into plain text and safe HTML.
func ParseDescription(raw json.RawMessage) (plain string, safeHTML string) {
	if len(raw) == 0 {
		return "", ""
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return "", ""
	}

	// Simple string description
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err == nil {
			return LegacyToPlainAndHTML(s)
		}
	}

	// JSON chat component
	var comp map[string]any
	if err := json.Unmarshal(trimmed, &comp); err == nil {
		var pb, hb strings.Builder
		renderComponent(comp, compStyle{}, &pb, &hb)
		return normalizeWhitespace(pb.String()), strings.TrimSpace(hb.String())
	}

	// Array of components
	var arr []any
	if err := json.Unmarshal(trimmed, &arr); err == nil {
		var pb, hb strings.Builder
		for _, item := range arr {
			renderAny(item, compStyle{}, &pb, &hb)
		}
		return normalizeWhitespace(pb.String()), strings.TrimSpace(hb.String())
	}

	return "", ""
}

type compStyle struct {
	color         string
	bold          bool
	italic        bool
	underlined    bool
	strikethrough bool
}

func renderAny(v any, parent compStyle, pb, hb *strings.Builder) {
	switch x := v.(type) {
	case string:
		p, h := legacyWithBaseStyle(x, parent)
		pb.WriteString(p)
		hb.WriteString(h)
	case map[string]any:
		renderComponent(x, parent, pb, hb)
	case []any:
		for _, item := range x {
			renderAny(item, parent, pb, hb)
		}
	}
}

func renderComponent(m map[string]any, parent compStyle, pb, hb *strings.Builder) {
	st := parent
	if c, ok := m["color"].(string); ok && c != "" {
		st.color = resolveColor(c)
	}
	if b, ok := m["bold"].(bool); ok {
		st.bold = b
	}
	if b, ok := m["italic"].(bool); ok {
		st.italic = b
	}
	if b, ok := m["underlined"].(bool); ok {
		st.underlined = b
	}
	if b, ok := m["strikethrough"].(bool); ok {
		st.strikethrough = b
	}

	if text, ok := m["text"].(string); ok && text != "" {
		p, h := legacyWithBaseStyle(text, st)
		pb.WriteString(p)
		hb.WriteString(h)
	}
	if extra, ok := m["extra"].([]any); ok {
		for _, item := range extra {
			renderAny(item, st, pb, hb)
		}
	}
}

func resolveColor(c string) string {
	c = strings.ToLower(strings.TrimSpace(c))
	if hex, ok := namedColors[c]; ok {
		return hex
	}
	if strings.HasPrefix(c, "#") && (len(c) == 7 || len(c) == 4) {
		for _, ch := range c[1:] {
			if !strings.ContainsRune("0123456789abcdef", ch) {
				return ""
			}
		}
		return c
	}
	return ""
}

// LegacyToPlainAndHTML strips § codes for plain text and emits safe escaped HTML spans.
func LegacyToPlainAndHTML(s string) (string, string) {
	p, h := legacyWithBaseStyle(s, compStyle{})
	return normalizeWhitespace(p), strings.TrimSpace(h)
}

func legacyWithBaseStyle(s string, base compStyle) (string, string) {
	var pb, hb, seg strings.Builder
	cur := base
	runes := []rune(s)

	flush := func() {
		if seg.Len() == 0 {
			return
		}
		chunk := seg.String()
		seg.Reset()
		pb.WriteString(chunk)
		writeStyledSpan(&hb, chunk, cur)
	}

	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if (r == '§' || r == '\u00a7') && i+1 < len(runes) {
			next := unicodeToLowerASCII(runes[i+1])
			// Handle hex format §x§R§R§G§G§B§B
			if next == 'x' && i+13 < len(runes) {
				var hexBuf strings.Builder
				valid := true
				for j := 0; j < 6; j++ {
					if runes[i+2+j*2] != '§' && runes[i+2+j*2] != '\u00a7' {
						valid = false
						break
					}
					hc := unicodeToLowerASCII(runes[i+3+j*2])
					if !strings.ContainsRune("0123456789abcdef", hc) {
						valid = false
						break
					}
					hexBuf.WriteRune(hc)
				}
				if valid {
					flush()
					cur = compStyle{color: "#" + hexBuf.String()}
					i += 13
					continue
				}
			}

			if hex, ok := mcColorHex[next]; ok {
				flush()
				cur = compStyle{color: hex}
				i++
				continue
			}
			switch next {
			case 'l':
				flush()
				cur.bold = true
				i++
				continue
			case 'o':
				flush()
				cur.italic = true
				i++
				continue
			case 'n':
				flush()
				cur.underlined = true
				i++
				continue
			case 'm':
				flush()
				cur.strikethrough = true
				i++
				continue
			case 'k':
				i++
				continue
			case 'r':
				flush()
				cur = compStyle{}
				i++
				continue
			}
		}
		// Strip Minecraft legacy &#RRGGBB inline format sometimes used in MOTDs
		if r == '&' && i+7 < len(runes) && runes[i+1] == '#' {
			hex := strings.ToLower(string(runes[i+2 : i+8]))
			if resolved := resolveColor("#" + hex); resolved != "" {
				flush()
				cur = compStyle{color: resolved}
				i += 7
				continue
			}
		}
		if r == '\r' {
			continue
		}
		seg.WriteRune(r)
	}
	flush()
	return pb.String(), hb.String()
}

func unicodeToLowerASCII(r rune) rune {
	if r >= 'A' && r <= 'Z' {
		return r + ('a' - 'A')
	}
	return r
}

func writeStyledSpan(hb *strings.Builder, chunk string, st compStyle) {
	escaped := html.EscapeString(chunk)
	escaped = strings.ReplaceAll(escaped, "\n", "<br>")

	var styles []string
	if st.color != "" {
		styles = append(styles, "--mc-c:"+st.color)
	}
	if st.bold {
		styles = append(styles, "font-weight:700")
	}
	if st.italic {
		styles = append(styles, "font-style:italic")
	}
	var dec []string
	if st.underlined {
		dec = append(dec, "underline")
	}
	if st.strikethrough {
		dec = append(dec, "line-through")
	}
	if len(dec) > 0 {
		styles = append(styles, "text-decoration:"+strings.Join(dec, " "))
	}

	if len(styles) == 0 {
		hb.WriteString(escaped)
		return
	}
	cls := "mc-seg"
	if st.color != "" {
		cls = "mc-seg mc-colored"
	}
	hb.WriteString(`<span class="`)
	hb.WriteString(cls)
	hb.WriteString(`" style="`)
	hb.WriteString(strings.Join(styles, ";"))
	hb.WriteString(`">`)
	hb.WriteString(escaped)
	hb.WriteString(`</span>`)
}

func normalizeWhitespace(s string) string {
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) > 0 {
			out = append(out, strings.Join(fields, " "))
		}
	}
	return strings.Join(out, " ")
}
