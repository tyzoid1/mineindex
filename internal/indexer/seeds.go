package indexer

// SeedEntry represents a known public Minecraft server address from open community directories.
// Includes a few mirror pairs to demonstrate live deduplication into one canonical project card.
type SeedEntry struct {
	Address     string
	Name        string
	Edition     string // java | bedrock | auto
	Region      string // ru | global
	Source      string
	Description string
	Website     string
	Tags        []string
}

var OpenSeedList = []SeedEntry{
	// --- Крупные RU/CIS серверы (включая реальные зеркала) ---
	{Address: "play.funtime.su", Name: "FunTime", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Популярный сервер анархии с ивентами, аукционами и регулярными вайпами.", Website: "https://funtime.su", Tags: []string{"anarchy", "pvp", "economy", "wipe"}},
	{Address: "mc.funtime.su", Name: "FunTime", Edition: "java", Region: "ru", Source: "open-mirrors", Tags: []string{"anarchy"}},
	{Address: "mc.reallyworld.ru", Name: "ReallyWorld", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Крупнейший гриферский проект с PvP-аренами, кланами и сезонами.", Website: "https://reallyworld.ru", Tags: []string{"grief", "survival", "pvp", "clans"}},
	{Address: "play.reallyworld.ru", Name: "ReallyWorld", Edition: "java", Region: "ru", Source: "open-mirrors", Tags: []string{"grief"}},
	{Address: "lite.holyworld.ru", Name: "HolyWorld", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Лайт-анархия и классическое выживание с частыми обновлениями.", Website: "https://holyworld.ru", Tags: []string{"anarchy", "survival", "pvp"}},
	{Address: "mc.holyworld.ru", Name: "HolyWorld", Edition: "java", Region: "ru", Source: "open-mirrors", Tags: []string{"anarchy"}},
	{Address: "mc.mineblaze.net", Name: "MineBlaze", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Выживание, BedWars, SkyWars, гриф и десятки мини-игр.", Tags: []string{"survival", "minigames", "bedwars", "skywars"}},
	{Address: "mc.dexland.org", Name: "DexLand", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Мультирежимный сервер с выживанием, анархией и дуэлями.", Tags: []string{"survival", "anarchy", "duels"}},
	{Address: "spookytime.net", Name: "SpookyTime", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Анархический сервер в стиле FunTime с кастомными предметами.", Tags: []string{"anarchy", "copy-funtime", "pvp"}},
	{Address: "mc.masedworld.net", Name: "MasedWorld", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Выживание, мини-игры, BedWars, кланы и кейсы.", Tags: []string{"survival", "minigames", "bedwars"}},
	{Address: "mc.aresmine.me", Name: "AresMine", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Гриферское выживание, дуэли и ежедневные ивенты.", Tags: []string{"grief", "duels", "pvp"}},
	{Address: "play.rustme.net", Name: "RustMe", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Режим в духе Rust внутри Minecraft: рейды, оружие, кланы.", Tags: []string{"pvp", "clans", "survival"}},
	{Address: "mc.politmine.ru", Name: "PolitMine", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Военно-политический сервер с картой мира, городами и войнами.", Tags: []string{"polit", "roleplay", "economy"}},
	{Address: "mc.hypemc.pro", Name: "HypeMC", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Большой хаб с выживанием, анархией и мини-играми.", Tags: []string{"survival", "minigames", "anarchy"}},
	{Address: "mc.raidmine.com", Name: "RaidMine", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Рейды, анархия, выживание и PvP-ивенты.", Tags: []string{"anarchy", "grief", "pvp"}},
	{Address: "mc.bigcraft.pro", Name: "BigCraft", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Классическое выживание и мини-игры для большой компании.", Tags: []string{"survival", "minigames"}},
	{Address: "mc.skycave.pro", Name: "SkyCave", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Гриф, скайблок и выживание с экономикой.", Tags: []string{"skyblock", "grief", "economy"}},
	{Address: "mc.artygrief.net", Name: "ArtyGrief", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Гриферское выживание и дуэли с бесплатными китами.", Tags: []string{"grief", "pvp", "free-donate"}},
	{Address: "play.cheatmine.net", Name: "CheatMine", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Выживание, анархия, BedWars и SkyWars.", Tags: []string{"anarchy", "survival", "bedwars"}},
	{Address: "mc.forscraft.net", Name: "ForsCraft", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Выживание и мини-игры со старых версий до актуальных.", Tags: []string{"survival", "minigames"}},
	{Address: "tm.funnymc.net", Name: "FunnyMC", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Анархия, SkyBlock, SMP выживание, BedWars и ферма.", Tags: []string{"survival", "skyblock", "anarchy", "smp"}},
	{Address: "mc.skytime.su", Name: "SkyTime", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Анархия, выживание и гриф с частыми вайпами.", Tags: []string{"anarchy", "grief", "wipe"}},
	{Address: "mc.vimemc.ru", Name: "VimeMC", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Мини-игры, BedWars, дуэли и выживание.", Tags: []string{"minigames", "bedwars", "duels"}},
	{Address: "mc.agerapvp.club", Name: "AgeraPvP", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "PvP-тренировки, дуэли и соревновательные мини-игры.", Tags: []string{"pvp", "duels", "minigames"}},
	{Address: "mc.migosmc.net", Name: "MigosMc", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "12+ режимов: SMP, анархия, один блок, BedWars и Roleplay.", Tags: []string{"smp", "oneblock", "roleplay", "bedwars"}},
	{Address: "mc.mineland.net", Name: "Mineland Network", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Creative+, SkyBlock, BedWars и пользовательские мини-игры.", Tags: []string{"creative", "skyblock", "bedwars", "minigames"}},
	{Address: "play.teslacraft.org", Name: "TeslaCraft", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Классический проект с 40+ мини-играми и выживанием.", Tags: []string{"minigames", "survival", "bedwars"}},
	{Address: "mc.politcore.ru", Name: "PolitCore", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Политический сервер с нациями, экономикой и дипломатией.", Tags: []string{"polit", "economy", "roleplay"}},
	{Address: "play.justmc.io", Name: "JustMC", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Творческий сервер Creative+ с программированием своих мини-игр.", Tags: []string{"creative", "minigames"}},
	{Address: "play.saturn-x.space", Name: "Saturn-X", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Анархия, гриф и копии популярных режимов.", Tags: []string{"anarchy", "grief"}},
	{Address: "play.slimeworld.fun", Name: "SlimeWorld", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Выживание, гриф и PvP с ивентами.", Tags: []string{"survival", "grief", "pvp"}},
	{Address: "lv.ragemine.net", Name: "RageMine", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Выживание, анархия и мини-игры для игры с друзьями.", Tags: []string{"survival", "anarchy"}},
	{Address: "mc.fakepixel.fun", Name: "Fakepixel Network", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "SkyBlock RPG, BedWars и мини-игры без лицензии.", Tags: []string{"skyblock", "rpg", "bedwars"}},
	{Address: "play.atlantis.su", Name: "Atlantis", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Большой игровой проект с ивентами и выживанием.", Tags: []string{"survival", "pvp"}},
	{Address: "mc.solitude.su", Name: "Solitude", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Выживание и спокойная игра в сообществе.", Tags: []string{"survival", "smp", "vanilla"}},
	{Address: "top.magicworld.pw", Name: "MagicWorld", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Копия ReallyWorld/FunTime с PvP и дуэлями.", Tags: []string{"copy-reallyworld", "copy-funtime", "pvp"}},
	{Address: "gg.bomjpvp.top", Name: "BomjPvP", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "BoxPvP, кланы, боссы, кейсы и квесты.", Tags: []string{"boxpvp", "pvp", "clans"}},
	{Address: "etty.su", Name: "ETERNITY", Edition: "java", Region: "ru", Source: "open-ru-dir", Description: "Выживание, скайблок и столбы удачи.", Tags: []string{"survival", "skyblock", "duels"}},

	// --- Глобальные / кроссплатформенные серверы (для масштаба и тестов) ---
	{Address: "mc.hypixel.net", Name: "Hypixel", Edition: "java", Region: "global", Source: "open-global-dir", Description: "Крупнейшая в мире сеть мини-игр: SkyBlock, BedWars, SkyWars, Duels.", Website: "https://hypixel.net", Tags: []string{"minigames", "bedwars", "skyblock", "duels"}},
	{Address: "play.hypixel.net", Name: "Hypixel", Edition: "java", Region: "global", Source: "open-mirrors", Tags: []string{"minigames"}},
	{Address: "play.cubecraft.net", Name: "CubeCraft", Edition: "java", Region: "global", Source: "open-global-dir", Description: "EggWars, SkyWars и быстрые мини-игры.", Website: "https://cubecraft.net", Tags: []string{"minigames", "skywars"}},
	{Address: "play.pika-network.net", Name: "PikaNetwork", Edition: "java", Region: "global", Source: "open-global-dir", Description: "BedWars, SkyBlock, Lifesteal и Prison без лицензии.", Tags: []string{"bedwars", "skyblock", "lifesteal", "prison"}},
	{Address: "play.jartexnetwork.com", Name: "JartexNetwork", Edition: "java", Region: "global", Source: "open-global-dir", Description: "SkyBlock, BedWars, Prison и Lifesteal.", Tags: []string{"bedwars", "skyblock", "prison", "lifesteal"}},
	{Address: "donutsmp.net", Name: "DonutSMP", Edition: "java", Region: "global", Source: "open-global-dir", Description: "Огромный SMP-сервер с хардкорной экономикой и PvP.", Tags: []string{"smp", "economy", "pvp", "crossplay"}},
	{Address: "2b2t.org", Name: "2b2t", Edition: "java", Region: "global", Source: "open-global-dir", Description: "Старейший анархический сервер Minecraft без правил и вайпов.", Tags: []string{"anarchy", "vanilla"}},
	{Address: "earthmc.net", Name: "EarthMC", Edition: "java", Region: "global", Source: "open-global-dir", Description: "Геополитический сервер с картой Земли, городами и нациями.", Tags: []string{"polit", "roleplay", "economy"}},
	{Address: "play.wynncraft.com", Name: "Wynncraft", Edition: "java", Region: "global", Source: "open-global-dir", Description: "Масштабная MMORPG внутри ванильного клиента Minecraft.", Tags: []string{"rpg", "economy"}},
	{Address: "play.opblocks.com", Name: "OPBlocks", Edition: "java", Region: "global", Source: "open-global-dir", Description: "Prison, SkyBlock, Survival и Cobblemon.", Tags: []string{"prison", "skyblock", "cobblemon", "crossplay"}},
	{Address: "hub.manacube.com", Name: "ManaCube", Edition: "java", Region: "global", Source: "open-global-dir", Description: "Parkour, SkyBlock, Prison и SMP.", Tags: []string{"parkour", "skyblock", "prison", "smp"}},
	{Address: "play.mc-complex.com", Name: "Complex Gaming", Edition: "java", Region: "global", Source: "open-global-dir", Description: "SkyBlock, Cobblemon, Survival и Pixelmon.", Tags: []string{"skyblock", "cobblemon", "mods", "crossplay"}},
	{Address: "play.minemen.club", Name: "Minemen Club", Edition: "java", Region: "global", Source: "open-global-dir", Description: "Соревновательные PvP-дуэли и практика.", Tags: []string{"pvp", "duels"}},

	// --- Bedrock Edition (телефоны / кроссплатформа) ---
	{Address: "play.inpvp.net", Name: "InPvP (Bedrock)", Edition: "bedrock", Region: "global", Source: "open-bedrock-dir", Description: "Bedrock сервер мини-игр и выживания.", Tags: []string{"minigames", "pvp", "crossplay"}},
	{Address: "play.lbsg.net", Name: "Lifeboat (Bedrock)", Edition: "bedrock", Region: "global", Source: "open-bedrock-dir", Description: "Крупный Bedrock сервер: SkyWars, Survival Mode, Prison.", Tags: []string{"survival", "skywars", "prison", "crossplay"}},
	{Address: "mco.cubecraft.net", Name: "CubeCraft (Bedrock)", Edition: "bedrock", Region: "global", Source: "open-bedrock-dir", Description: "Официальный Bedrock хаб CubeCraft: EggWars, SkyWars.", Tags: []string{"minigames", "skywars", "crossplay"}},
	{Address: "play.galaxite.net", Name: "Galaxite (Bedrock)", Edition: "bedrock", Region: "global", Source: "open-bedrock-dir", Description: "Bedrock мини-игры и уникальные режимы.", Tags: []string{"minigames", "crossplay"}},
	{Address: "geo.hivebedrock.network", Name: "The Hive (Bedrock)", Edition: "bedrock", Region: "global", Source: "open-bedrock-dir", Description: "Популярный Bedrock сервер с мини-играми и ивентами.", Tags: []string{"minigames", "crossplay"}},
}
