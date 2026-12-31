package indexer

import (
	"regexp"
	"strings"

	"mcmon/internal/store"
)

var (
	discordRe  = regexp.MustCompile(`(?i)(?:https?://)?(?:www\.)?(?:discord\.gg|discord\.com/invite)/([a-zA-Z0-9_-]{3,32})`)
	telegramRe = regexp.MustCompile(`(?i)(?:https?://)?(?:www\.)?t\.me/([a-zA-Z0-9_]{4,36})`)
	vkRe       = regexp.MustCompile(`(?i)(?:https?://)?(?:www\.)?vk\.com/([a-zA-Z0-9_.]{3,40})`)
	youtubeRe  = regexp.MustCompile(`(?i)(?:https?://)?(?:www\.)?(?:youtube\.com/(?:@|c/|channel/)?[a-zA-Z0-9_.-]{3,48}|youtu\.be/[a-zA-Z0-9_-]{6,16})`)
)

// ExtractSocials parses public social/community links from server MOTDs, descriptions, and API fields.
func ExtractSocials(existing store.Socials, texts ...string) store.Socials {
	out := store.Socials{
		Website:  SafeURL(existing.Website),
		Discord:  SafeURL(existing.Discord),
		Telegram: SafeURL(existing.Telegram),
		VK:       SafeURL(existing.VK),
		YouTube:  SafeURL(existing.YouTube),
	}
	for _, txt := range texts {
		if txt == "" {
			continue
		}
		if out.Discord == "" {
			if m := discordRe.FindStringSubmatch(txt); len(m) > 1 {
				out.Discord = "https://discord.gg/" + m[1]
			}
		}
		if out.Telegram == "" {
			if m := telegramRe.FindStringSubmatch(txt); len(m) > 1 {
				out.Telegram = "https://t.me/" + m[1]
			}
		}
		if out.VK == "" {
			if m := vkRe.FindStringSubmatch(txt); len(m) > 1 {
				out.VK = "https://vk.com/" + m[1]
			}
		}
		if out.YouTube == "" {
			if m := youtubeRe.FindString(txt); m != "" {
				if !strings.HasPrefix(strings.ToLower(m), "http") {
					m = "https://" + m
				}
				out.YouTube = SafeURL(m)
			}
		}
	}
	return out
}

// SafeURL allows only http/https links and rejects javascript:/data:/whitespace URLs.
func SafeURL(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" || len(s) > 220 {
		return ""
	}
	if !strings.Contains(s, "://") && strings.Contains(s, ".") && !strings.ContainsAny(s, " \t\n<>\"'") {
		s = "https://" + s
	}
	low := strings.ToLower(s)
	if !strings.HasPrefix(low, "https://") && !strings.HasPrefix(low, "http://") {
		return ""
	}
	if strings.ContainsAny(s, " \t\n\r<>\"'") {
		return ""
	}
	return s
}
