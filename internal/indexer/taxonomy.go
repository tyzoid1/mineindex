package indexer

import (
	"strings"

	"mcmon/internal/mcping"
	"mcmon/internal/store"
)

type tagRule struct {
	slug     string
	name     string
	category string
	keywords []string
}

var taxonomy = []tagRule{
	// Режимы игры
	{"survival", "Выживание", "Режим", []string{"выживан", "survival", "сурв", "surv"}},
	{"anarchy", "Анархия", "Режим", []string{"анархи", "anarchy", "анка"}},
	{"grief", "Гриф", "Режим", []string{"гриф", "grief"}},
	{"smp", "SMP", "Режим", []string{"smp", "смп"}},
	{"vanilla", "Ванильные", "Режим", []string{"ванилл", "vanilla", "ваниль"}},
	{"skyblock", "Скайблок", "Режим", []string{"скайблок", "skyblock", "sky block"}},
	{"oneblock", "Один блок", "Режим", []string{"один блок", "одинблок", "oneblock", "one block"}},
	{"boxpvp", "Box PvP", "Режим", []string{"boxpvp", "box pvp", "бокc пвп", "бокспвп"}},
	{"pvp", "PvP", "Режим", []string{"pvp", "пвп", "kitpvp", "китпвп", "кит пвп"}},
	{"duels", "Дуэли", "Режим", []string{"дуэл", "duel"}},
	{"bedwars", "BedWars", "Мини-игры", []string{"bedwars", "bed wars", "бедварс", "бед варс"}},
	{"skywars", "SkyWars", "Мини-игры", []string{"skywars", "sky wars", "скайварс", "скай варс"}},
	{"minigames", "Мини-игры", "Мини-игры", []string{"мини-игр", "миниигр", "minigame", "mini-game", "arcade", "аркад"}},
	{"prison", "Тюрьма", "Режим", []string{"prison", "тюрьм"}},
	{"rpg", "RPG", "Режим", []string{"rpg", "рпг", "mmorpg", "мморпг", "квест", "quest"}},
	{"roleplay", "Roleplay", "Режим", []string{"roleplay", "rp ", "рп ", "ролеплей", "ролев"}},
	{"polit", "Политические", "Тематика", []string{"полит", "polit", "towny", "earth", "наци", "государств"}},
	{"lifesteal", "LifeSteal", "Режим", []string{"lifesteal", "лайфстил"}},
	{"hardcore", "Хардкор", "Режим", []string{"хардкор", "hardcore"}},
	{"creative", "Креатив", "Режим", []string{"креатив", "creative"}},
	{"parkour", "Паркур", "Мини-игры", []string{"паркур", "parkour"}},

	// Копии популярных серверов (высокочастотные RU SEO запросы)
	{"copy-reallyworld", "Копии ReallyWorld", "Копии", []string{"reallyworld", "риливорлд", "риллик", "rw ", "копия rw"}},
	{"copy-funtime", "Копии FunTime", "Копии", []string{"funtime", "фантайм", "копия ft"}},
	{"copy-holyworld", "Копии HolyWorld", "Копии", []string{"holyworld", "холиворлд", "копия hw"}},

	// Особенности и моды
	{"wipe", "Свежий вайп", "События", []string{"вайп", "wipe", "новый сезон", "открыт"}},
	{"free-donate", "Бесплатный донат", "Бонусы", []string{"/free", "бесплатный донат", "бесплатн", "халяв", "админк"}},
	{"voice", "Голосовой чат", "Возможности", []string{"войс", "voice", "голосов"}},
	{"no-grief", "Без грифа", "Возможности", []string{"без гриф", "no grief", "nogrief"}},
	{"no-p2w", "Без доната", "Бонусы", []string{"без донат", "no p2w", "non-p2w", "no-p2w"}},
	{"economy", "Экономика", "Возможности", []string{"эконом", "economy", "аукцион", "auction", "jobs"}},
	{"clans", "Кланы", "Возможности", []string{"клан", "clan", "factions"}},
	{"crossplay", "Java + Bedrock", "Платформа", []string{"crossplay", "cross-play", "кросспл", "телефон", "пк+телефон", "bedrock"}},
	{"mods", "С модами", "Моды", []string{"мод", "create", "cobblemon", "pixelmon", "hitech", "technomagic", "modpack", "forge", "fabric"}},
	{"cobblemon", "Cobblemon", "Моды", []string{"cobblemon", "кобблмон", "pokemon", "покемон"}},
}

// ClassifyTags automatically assigns structured Russian tags from ping metadata + curated hints.
func ClassifyTags(res mcping.Result, hintName, description string, extraSlugs []string) []store.TagRef {
	haystack := strings.ToLower(strings.Join([]string{hintName, res.Host, res.MOTD, res.Version, description}, " "))
	seen := make(map[string]bool)
	var out []store.TagRef

	add := func(t store.TagRef) {
		if t.Slug == "" || seen[t.Slug] {
			return
		}
		seen[t.Slug] = true
		out = append(out, t)
	}

	if res.Edition == "bedrock" {
		add(store.TagRef{Slug: "bedrock", Name: "Bedrock", Category: "Платформа"})
	} else {
		add(store.TagRef{Slug: "java", Name: "Java", Category: "Платформа"})
	}

	if res.Modded {
		add(store.TagRef{Slug: "mods", Name: "С модами", Category: "Моды"})
	}

	// Map explicit extra slugs
	ruleMap := make(map[string]tagRule, len(taxonomy))
	for _, r := range taxonomy {
		ruleMap[r.slug] = r
	}
	for _, s := range extraSlugs {
		if r, ok := ruleMap[s]; ok {
			add(store.TagRef{Slug: r.slug, Name: r.name, Category: r.category})
		}
	}

	// Keyword auto-detection
	for _, r := range taxonomy {
		for _, kw := range r.keywords {
			if strings.Contains(haystack, kw) {
				add(store.TagRef{Slug: r.slug, Name: r.name, Category: r.category})
				break
			}
		}
	}

	// Keep tag list tight and useful (max 10 tags per server)
	if len(out) > 10 {
		out = out[:10]
	}
	return out
}
