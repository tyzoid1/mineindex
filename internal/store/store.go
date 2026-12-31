package store

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"

	_ "modernc.org/sqlite"

	"mcmon/internal/mcping"
)

type Store struct {
	db       *sql.DB
	upsertMu sync.Mutex
}

type Server struct {
	ID             int64         `json:"id"`
	Slug           string        `json:"slug"`
	Name           string        `json:"name"`
	PrimaryAddress string        `json:"primaryAddress"`
	Edition        string        `json:"edition"` // java | bedrock
	Region         string        `json:"region"`  // ru | global
	Source         string        `json:"source"`
	ResolvedIP     string        `json:"resolvedIp"`
	ConnectPort    int           `json:"connectPort"`
	Online         bool          `json:"online"`
	PlayersOnline  int           `json:"playersOnline"`
	PlayersMax     int           `json:"playersMax"`
	FairPlayers    int           `json:"fairPlayers"`
	FakeFlag       string        `json:"fakeFlag,omitempty"`
	PeakPlayers    int           `json:"peakPlayers"`
	AvgPlayers24h  int           `json:"avgPlayers24h"`
	Version        string        `json:"version"`
	Protocol       int           `json:"protocol"`
	MOTD           string        `json:"motd"`
	MOTDHTML       string        `json:"motdHtml"`
	Favicon        string        `json:"favicon,omitempty"`
	FaviconHash    string        `json:"faviconHash,omitempty"`
	LatencyMs      int           `json:"latencyMs"`
	UptimePct      float64       `json:"uptimePct"`
	ChecksTotal    int           `json:"checksTotal"`
	ChecksOnline   int           `json:"checksOnline"`
	MirrorCount    int           `json:"mirrorCount"`
	Mirrors        []Mirror      `json:"mirrors,omitempty"`
	Tags           []TagRef      `json:"tags"`
	Sparkline      []int         `json:"sparkline,omitempty"`
	Modded         bool          `json:"modded"`
	ModCount       int           `json:"modCount"`
	BoostScore     int           `json:"boostScore"`
	VotesTotal     int           `json:"votesTotal"`
	VotesMonth     int           `json:"votesMonth"`
	LastCheckedAt  time.Time     `json:"lastCheckedAt"`
	CreatedAt      time.Time     `json:"createdAt"`
	Description    string        `json:"description,omitempty"`
	Website        string        `json:"website,omitempty"`
	Discord        string        `json:"discord,omitempty"`
	Telegram       string        `json:"telegram,omitempty"`
	VK             string        `json:"vk,omitempty"`
	YouTube        string        `json:"youtube,omitempty"`
}

type Mirror struct {
	Address     string    `json:"address"`
	Edition     string    `json:"edition"`
	ResolvedIP  string    `json:"resolvedIp"`
	ConnectPort int       `json:"connectPort"`
	IsPrimary   bool      `json:"isPrimary"`
	Source      string    `json:"source"`
	LastSeenAt  time.Time `json:"lastSeenAt"`
}

type TagRef struct {
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Count    int    `json:"count,omitempty"`
}

type SamplePoint struct {
	Timestamp int64 `json:"ts"`
	Players   int   `json:"players"`
	Online    bool  `json:"online"`
	LatencyMs int   `json:"latencyMs"`
}

type ListParams struct {
	Query      string
	Tag        string
	Edition    string
	Region     string
	Slugs      []string
	MinPlayers int
	MaxPlayers int
	OnlyOnline bool
	Sort       string // fair | online | votes | latency | mirrors | newest
	Page       int
	PageSize   int
}

type ListResult struct {
	Items      []Server `json:"items"`
	Total      int      `json:"total"`
	Page       int      `json:"page"`
	PageSize   int      `json:"pageSize"`
	TotalPages int      `json:"totalPages"`
}

type Stats struct {
	TotalServers   int       `json:"totalServers"`
	OnlineServers  int       `json:"onlineServers"`
	TotalPlayers   int       `json:"totalPlayers"`
	FairPlayers    int       `json:"fairPlayers"`
	TotalVotes     int       `json:"totalVotes"`
	MirrorsMerged  int       `json:"mirrorsMerged"`
	TotalMirrors   int       `json:"totalMirrors"`
	TotalSamples   int       `json:"totalSamples"`
	FakeFlagged    int       `json:"fakeFlagged"`
	AvgLatencyMs   int       `json:"avgLatencyMs"`
	QueuePending   int       `json:"queuePending"`
	LastCheckedAt  time.Time `json:"lastCheckedAt"`
	SourcesCount   int       `json:"sourcesCount"`
}

type UpsertOutcome struct {
	Server       Server `json:"server"`
	Created      bool   `json:"created"`
	MergedMirror bool   `json:"mergedMirror"`
	MergedWith   string `json:"mergedWith,omitempty"`
}

type VoteResult struct {
	VotesTotal   int       `json:"votesTotal"`
	VotesMonth   int       `json:"votesMonth"`
	NextVoteAt   time.Time `json:"nextVoteAt"`
	AlreadyVoted bool      `json:"alreadyVoted,omitempty"`
}

type BoostRequest struct {
	ID            int64     `json:"id"`
	ServerAddress string    `json:"serverAddress"`
	Plan          string    `json:"plan"`
	Contact       string    `json:"contact"`
	Comment       string    `json:"comment,omitempty"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"createdAt"`
}

type Socials struct {
	Website  string `json:"website,omitempty"`
	Discord  string `json:"discord,omitempty"`
	Telegram string `json:"telegram,omitempty"`
	VK       string `json:"vk,omitempty"`
	YouTube  string `json:"youtube,omitempty"`
}

type ServerSuggestion struct {
	ID          int64     `json:"id"`
	ServerSlug  string    `json:"serverSlug"`
	Website     string    `json:"website,omitempty"`
	Discord     string    `json:"discord,omitempty"`
	Telegram    string    `json:"telegram,omitempty"`
	VK          string    `json:"vk,omitempty"`
	YouTube     string    `json:"youtube,omitempty"`
	Description string    `json:"description,omitempty"`
	Contact     string    `json:"contact,omitempty"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
}

type QueueCandidate struct {
	Address     string
	Name        string
	Region      string
	Edition     string
	Source      string
	Description string
	Website     string
	Discord     string
	Telegram    string
	VK          string
	YouTube     string
	TagsCSV     string
	Tries       int
}

type CollectionCard struct {
	Key          string   `json:"key"`
	Title        string   `json:"title"`
	Subtitle     string   `json:"subtitle"`
	FilterQuery  string   `json:"filterQuery"`
	ServerCount  int      `json:"serverCount"`
	PlayersTotal int      `json:"playersTotal"`
	PreviewIcons []string `json:"previewIcons"`
	PreviewNames []string `json:"previewNames"`
}

func Open(path string) (*Store, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=synchronous(NORMAL)", path)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate() error {
	schema := `
CREATE TABLE IF NOT EXISTS servers (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	slug TEXT NOT NULL UNIQUE,
	name TEXT NOT NULL,
	primary_address TEXT NOT NULL UNIQUE,
	edition TEXT NOT NULL DEFAULT 'java',
	region TEXT NOT NULL DEFAULT 'ru',
	source TEXT NOT NULL DEFAULT 'seed',
	resolved_ip TEXT NOT NULL DEFAULT '',
	connect_port INTEGER NOT NULL DEFAULT 25565,
	online INTEGER NOT NULL DEFAULT 0,
	players_online INTEGER NOT NULL DEFAULT 0,
	players_max INTEGER NOT NULL DEFAULT 0,
	fair_players INTEGER NOT NULL DEFAULT 0,
	fake_flag TEXT NOT NULL DEFAULT '',
	peak_players INTEGER NOT NULL DEFAULT 0,
	version TEXT NOT NULL DEFAULT '',
	protocol INTEGER NOT NULL DEFAULT 0,
	motd TEXT NOT NULL DEFAULT '',
	motd_html TEXT NOT NULL DEFAULT '',
	favicon TEXT NOT NULL DEFAULT '',
	favicon_hash TEXT NOT NULL DEFAULT '',
	motd_sig TEXT NOT NULL DEFAULT '',
	latency_ms INTEGER NOT NULL DEFAULT 0,
	checks_total INTEGER NOT NULL DEFAULT 0,
	checks_online INTEGER NOT NULL DEFAULT 0,
	modded INTEGER NOT NULL DEFAULT 0,
	mod_count INTEGER NOT NULL DEFAULT 0,
	boost_score INTEGER NOT NULL DEFAULT 0,
	description TEXT NOT NULL DEFAULT '',
	website TEXT NOT NULL DEFAULT '',
	last_checked_at INTEGER NOT NULL DEFAULT 0,
	created_at INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_servers_online_players ON servers(online DESC, fair_players DESC);
CREATE INDEX IF NOT EXISTS idx_servers_resolved ON servers(resolved_ip, connect_port);
CREATE INDEX IF NOT EXISTS idx_servers_favicon ON servers(favicon_hash);
CREATE INDEX IF NOT EXISTS idx_servers_region ON servers(region, edition);

CREATE TABLE IF NOT EXISTS server_mirrors (
	address TEXT PRIMARY KEY,
	server_id INTEGER NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
	edition TEXT NOT NULL DEFAULT 'java',
	resolved_ip TEXT NOT NULL DEFAULT '',
	connect_port INTEGER NOT NULL DEFAULT 25565,
	is_primary INTEGER NOT NULL DEFAULT 0,
	source TEXT NOT NULL DEFAULT 'seed',
	last_seen_at INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_mirrors_server ON server_mirrors(server_id);

CREATE TABLE IF NOT EXISTS server_tags (
	server_id INTEGER NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
	tag_slug TEXT NOT NULL,
	tag_name TEXT NOT NULL,
	tag_category TEXT NOT NULL,
	PRIMARY KEY (server_id, tag_slug)
);

CREATE INDEX IF NOT EXISTS idx_server_tags_slug ON server_tags(tag_slug);

CREATE TABLE IF NOT EXISTS online_samples (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	server_id INTEGER NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
	ts INTEGER NOT NULL,
	players INTEGER NOT NULL,
	online INTEGER NOT NULL,
	latency_ms INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_samples_server_ts ON online_samples(server_id, ts DESC);

CREATE TABLE IF NOT EXISTS server_votes (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	server_id INTEGER NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
	voter_hash TEXT NOT NULL,
	nickname TEXT NOT NULL DEFAULT '',
	created_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_votes_lookup ON server_votes(server_id, voter_hash, created_at DESC);

CREATE TABLE IF NOT EXISTS boost_requests (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	server_address TEXT NOT NULL,
	plan TEXT NOT NULL,
	contact TEXT NOT NULL,
	comment TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT 'new',
	created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS server_suggestions (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	server_slug TEXT NOT NULL,
	website TEXT NOT NULL DEFAULT '',
	discord TEXT NOT NULL DEFAULT '',
	telegram TEXT NOT NULL DEFAULT '',
	vk TEXT NOT NULL DEFAULT '',
	youtube TEXT NOT NULL DEFAULT '',
	description TEXT NOT NULL DEFAULT '',
	contact TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT 'new',
	created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS discovery_queue (
	address TEXT PRIMARY KEY,
	name TEXT NOT NULL DEFAULT '',
	region TEXT NOT NULL DEFAULT 'global',
	edition TEXT NOT NULL DEFAULT 'java',
	source TEXT NOT NULL DEFAULT 'discover',
	description TEXT NOT NULL DEFAULT '',
	website TEXT NOT NULL DEFAULT '',
	discord TEXT NOT NULL DEFAULT '',
	telegram TEXT NOT NULL DEFAULT '',
	vk TEXT NOT NULL DEFAULT '',
	youtube TEXT NOT NULL DEFAULT '',
	tags_csv TEXT NOT NULL DEFAULT '',
	state TEXT NOT NULL DEFAULT 'pending',
	tries INTEGER NOT NULL DEFAULT 0,
	last_try_at INTEGER NOT NULL DEFAULT 0,
	created_at INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_queue_state ON discovery_queue(state, tries, created_at);
`
	if _, err := s.db.Exec(schema); err != nil {
		return err
	}
	// Idempotent column upgrades for existing SQLite databases (zero data loss on VPS upgrades!).
	for _, stmt := range []string{
		`ALTER TABLE servers ADD COLUMN votes_total INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE servers ADD COLUMN votes_month INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE servers ADD COLUMN discord TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE servers ADD COLUMN telegram TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE servers ADD COLUMN vk TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE servers ADD COLUMN youtube TEXT NOT NULL DEFAULT ''`,
	} {
		_, err := s.db.Exec(stmt)
		if err != nil && !strings.Contains(strings.ToLower(err.Error()), "duplicate column") {
			return err
		}
	}
	return nil
}

// UpsertFromPing inserts or updates a server, automatically merging mirror addresses that share the same
// backend IP:port or exact same favicon+MOTD brand signature.
func (s *Store) UpsertFromPing(res mcping.Result, hintName, region, source, description, website string, tags []TagRef) (UpsertOutcome, error) {
	s.upsertMu.Lock()
	defer s.upsertMu.Unlock()

	addr := strings.ToLower(strings.TrimSpace(res.Address))
	if addr == "" {
		return UpsertOutcome{}, errors.New("empty server address")
	}
	nowUnix := time.Now().UTC().Unix()
	if !res.CheckedAt.IsZero() {
		nowUnix = res.CheckedAt.UTC().Unix()
	}

	motdSig := computeMOTDSig(res.MOTD)

	// 1. Exact mirror address match?
	var existingID int64
	var existingPrimary string
	err := s.db.QueryRow(`
		SELECT s.id, s.primary_address
		FROM server_mirrors m
		JOIN servers s ON s.id = m.server_id
		WHERE m.address = ?
	`, addr).Scan(&existingID, &existingPrimary)

	mergedMirror := false
	mergedWith := ""

	// 2. Smart mirror deduplication: same backend resolved_ip:connect_port AND a brand match
	// (favicon hash, normalized non-generic MOTD, or non-hosting root domain) to avoid false merges on shared anti-DDoS proxies/hosts.
	reqRoot := rootDomain(res.Host)
	onSharedHost := isSharedHostingDomain(reqRoot)
	if errors.Is(err, sql.ErrNoRows) && res.Online && res.ResolvedIP != "" && res.ConnectPort > 0 && !isSharedProxyIP(res.ResolvedIP) && !onSharedHost {
		rows, qerr := s.db.Query(`
			SELECT id, primary_address, favicon_hash, motd_sig, players_online
			FROM servers
			WHERE resolved_ip = ? AND connect_port = ? AND edition = ?
			LIMIT 20
		`, res.ResolvedIP, res.ConnectPort, res.Edition)
		if qerr == nil {
			for rows.Next() {
				var cid int64
				var caddr, cfav, cmotd string
				var cplayers int
				if serr := rows.Scan(&cid, &caddr, &cfav, &cmotd, &cplayers); serr == nil {
					if isSharedHostingDomain(rootDomain(caddr)) {
						continue
					}
					sameMotd := motdSig != "" && motdSig == cmotd
					sameFav := res.FaviconHash != "" && res.FaviconHash == cfav && (res.PlayersOnline > 0 || sameMotd)
					sameRoot := reqRoot != "" && reqRoot == rootDomain(caddr)
					if sameMotd || sameFav || sameRoot {
						existingID = cid
						existingPrimary = caddr
						mergedMirror = true
						mergedWith = caddr
						err = nil
						break
					}
				}
			}
			_ = rows.Close()
		}
	}

	// 3. Secondary mirror deduplication: identical favicon hash + identical normalized MOTD signature (brand match)
	if errors.Is(err, sql.ErrNoRows) && res.Online && res.FaviconHash != "" && motdSig != "" {
		err = s.db.QueryRow(`
			SELECT id, primary_address FROM servers
			WHERE favicon_hash = ? AND motd_sig = ? AND edition = ?
			LIMIT 1
		`, res.FaviconHash, motdSig, res.Edition).Scan(&existingID, &existingPrimary)
		if err == nil {
			mergedMirror = true
			mergedWith = existingPrimary
		}
	}

	// 4. Tertiary mirror deduplication: exact same root domain (e.g. play.funtime.su & mc.funtime.su) when players match closely
	if errors.Is(err, sql.ErrNoRows) && res.Online {
		root := rootDomain(res.Host)
		if root != "" && !isSharedHostingDomain(root) {
			rows, qerr := s.db.Query(`
				SELECT id, primary_address, players_online, favicon_hash
				FROM servers
				WHERE edition = ? AND (primary_address LIKE ? OR primary_address = ?)
				LIMIT 5
			`, res.Edition, "%."+root, root)
			if qerr == nil {
				for rows.Next() {
					var cid int64
					var caddr, cfav string
					var cplayers int
					if serr := rows.Scan(&cid, &caddr, &cplayers, &cfav); serr == nil {
						sameFav := res.FaviconHash != "" && res.FaviconHash == cfav
						closePlayers := absInt(cplayers-res.PlayersOnline) <= maxInt(3, cplayers/10)
						if sameFav || closePlayers {
							existingID = cid
							existingPrimary = caddr
							mergedMirror = true
							mergedWith = caddr
							err = nil
							break
						}
					}
				}
				_ = rows.Close()
			}
		}
	}

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return UpsertOutcome{}, err
	}

	created := false
	fairPlayers, fakeFlag := estimateFairPlayers(res)

	if errors.Is(err, sql.ErrNoRows) {
		created = true
		name := cleanServerName(hintName, res.Host, res.MOTD)
		slug := s.uniqueSlug(slugify(name))
		onlineInt := boolToInt(res.Online)
		moddedInt := boolToInt(res.Modded)
		if region == "" {
			region = "ru"
		}
		if source == "" {
			source = "user"
		}
		if res.ConnectPort <= 0 {
			if res.Edition == "bedrock" {
				res.ConnectPort = 19132
			} else {
				res.ConnectPort = 25565
			}
		}
		insertRes, ierr := s.db.Exec(`
			INSERT INTO servers (
				slug, name, primary_address, edition, region, source,
				resolved_ip, connect_port, online, players_online, players_max,
				fair_players, fake_flag, peak_players, version, protocol,
				motd, motd_html, favicon, favicon_hash, motd_sig,
				latency_ms, checks_total, checks_online, modded, mod_count,
				description, website, last_checked_at, created_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?, ?, ?, ?, ?, ?)
		`,
			slug, name, addr, res.Edition, region, source,
			res.ResolvedIP, res.ConnectPort, onlineInt, res.PlayersOnline, res.PlayersMax,
			fairPlayers, fakeFlag, res.PlayersOnline, res.Version, res.Protocol,
			res.MOTD, res.MOTDHTML, res.Favicon, res.FaviconHash, motdSig,
			res.LatencyMs, onlineInt, moddedInt, res.ModCount,
			strings.TrimSpace(description), strings.TrimSpace(website), nowUnix, nowUnix,
		)
		if ierr != nil {
			return UpsertOutcome{}, ierr
		}
		existingID, _ = insertRes.LastInsertId()
		existingPrimary = addr

		_, _ = s.db.Exec(`
			INSERT OR IGNORE INTO server_mirrors (address, server_id, edition, resolved_ip, connect_port, is_primary, source, last_seen_at)
			VALUES (?, ?, ?, ?, ?, 1, ?, ?)
		`, addr, existingID, res.Edition, res.ResolvedIP, res.ConnectPort, source, nowUnix)
	} else {
		// Record mirror if new
		_, _ = s.db.Exec(`
			INSERT INTO server_mirrors (address, server_id, edition, resolved_ip, connect_port, is_primary, source, last_seen_at)
			VALUES (?, ?, ?, ?, ?, 0, ?, ?)
			ON CONFLICT(address) DO UPDATE SET
				resolved_ip = CASE WHEN excluded.resolved_ip != '' THEN excluded.resolved_ip ELSE resolved_ip END,
				connect_port = CASE WHEN excluded.connect_port > 0 THEN excluded.connect_port ELSE connect_port END,
				last_seen_at = excluded.last_seen_at
		`, addr, existingID, res.Edition, res.ResolvedIP, res.ConnectPort, source, nowUnix)

		// Only overwrite core metrics if server answered online OR this is the primary address going offline
		if res.Online {
			// Check historical consistency to refine fake_flag (avoid flapping)
			if fairPlayers == res.PlayersOnline && fakeFlag == "" {
				fairPlayers, fakeFlag = s.refineFairPlayers(existingID, res)
			}
			_, uerr := s.db.Exec(`
				UPDATE servers SET
					resolved_ip = CASE WHEN ? != '' THEN ? ELSE resolved_ip END,
					connect_port = CASE WHEN ? > 0 THEN ? ELSE connect_port END,
					online = 1,
					players_online = ?,
					players_max = ?,
					fair_players = ?,
					fake_flag = ?,
					peak_players = MAX(peak_players, ?),
					version = CASE WHEN ? != '' THEN ? ELSE version END,
					protocol = CASE WHEN ? != 0 THEN ? ELSE protocol END,
					motd = CASE WHEN ? != '' THEN ? ELSE motd END,
					motd_html = CASE WHEN ? != '' THEN ? ELSE motd_html END,
					favicon = CASE WHEN ? != '' THEN ? ELSE favicon END,
					favicon_hash = CASE WHEN ? != '' THEN ? ELSE favicon_hash END,
					motd_sig = CASE WHEN ? != '' THEN ? ELSE motd_sig END,
					latency_ms = ?,
					checks_total = checks_total + 1,
					checks_online = checks_online + 1,
					modded = CASE WHEN ? = 1 THEN 1 ELSE modded END,
					mod_count = MAX(mod_count, ?),
					description = CASE WHEN description = '' AND ? != '' THEN ? ELSE description END,
					website = CASE WHEN website = '' AND ? != '' THEN ? ELSE website END,
					last_checked_at = ?
				WHERE id = ?
			`,
				res.ResolvedIP, res.ResolvedIP,
				res.ConnectPort, res.ConnectPort,
				res.PlayersOnline, res.PlayersMax,
				fairPlayers, fakeFlag,
				res.PlayersOnline,
				res.Version, res.Version,
				res.Protocol, res.Protocol,
				res.MOTD, res.MOTD,
				res.MOTDHTML, res.MOTDHTML,
				res.Favicon, res.Favicon,
				res.FaviconHash, res.FaviconHash,
				motdSig, motdSig,
				res.LatencyMs,
				boolToInt(res.Modded),
				res.ModCount,
				description, description,
				website, website,
				nowUnix,
				existingID,
			)
			if uerr != nil {
				return UpsertOutcome{}, uerr
			}
		} else if addr == existingPrimary {
			_, _ = s.db.Exec(`
				UPDATE servers SET
					online = 0,
					players_online = 0,
					fair_players = 0,
					checks_total = checks_total + 1,
					last_checked_at = ?
				WHERE id = ?
			`, nowUnix, existingID)
		}
	}

	// Update tags (merge new tags without wiping existing curated tags)
	for _, t := range tags {
		if t.Slug == "" || t.Name == "" {
			continue
		}
		_, _ = s.db.Exec(`
			INSERT OR IGNORE INTO server_tags (server_id, tag_slug, tag_name, tag_category)
			VALUES (?, ?, ?, ?)
		`, existingID, t.Slug, t.Name, t.Category)
	}

	// Store online sample (throttle to avoid duplicate samples within 45s)
	var lastSampleTS int64
	_ = s.db.QueryRow(`SELECT COALESCE(MAX(ts), 0) FROM online_samples WHERE server_id = ?`, existingID).Scan(&lastSampleTS)
	if nowUnix-lastSampleTS >= 45 || created {
		samplePlayers := 0
		if res.Online {
			samplePlayers = res.PlayersOnline
		}
		_, _ = s.db.Exec(`
			INSERT INTO online_samples (server_id, ts, players, online, latency_ms)
			VALUES (?, ?, ?, ?, ?)
		`, existingID, nowUnix, samplePlayers, boolToInt(res.Online), res.LatencyMs)
	}

	srv, err := s.GetServerByID(existingID, false)
	if err != nil {
		return UpsertOutcome{}, err
	}
	return UpsertOutcome{
		Server:       srv,
		Created:      created,
		MergedMirror: mergedMirror,
		MergedWith:   mergedWith,
	}, nil
}

// estimateFairPlayers applies lightweight anti-fake heuristics on a single ping response.
func estimateFairPlayers(res mcping.Result) (fair int, flag string) {
	if !res.Online || res.PlayersOnline <= 0 {
		return 0, ""
	}
	fair = res.PlayersOnline
	// Ignore large networks with modest decorative maxPlayers (like year 2026 or Bedrock 1000),
	// but still flag extreme Java ratios (> 3x max slots).
	if res.PlayersMax >= 10 && res.PlayersMax < 500 && res.PlayersOnline > res.PlayersMax && float64(res.PlayersOnline) > float64(res.PlayersMax)*1.25 {
		return res.PlayersMax, "Указано больше игроков, чем слотов"
	}
	if res.Edition == "java" && res.PlayersMax >= 500 && res.PlayersOnline > res.PlayersMax*3 {
		return res.PlayersMax, "Онлайн уточняется"
	}
	// Suspicious auto-slot pattern on mid-sized servers.
	if res.PlayersOnline >= 150 && res.PlayersMax > 0 && res.PlayersOnline == res.PlayersMax-1 {
		return int(float64(res.PlayersOnline) * 0.7), "Онлайн уточняется"
	}
	return fair, ""
}

// refineFairPlayers detects frozen / flatline online counts (common bot spoofing signature).
func (s *Store) refineFairPlayers(serverID int64, res mcping.Result) (int, string) {
	if res.PlayersOnline < 30 {
		return res.PlayersOnline, ""
	}
	rows, err := s.db.Query(`
		SELECT players FROM online_samples
		WHERE server_id = ? AND online = 1
		ORDER BY ts DESC LIMIT 8
	`, serverID)
	if err != nil {
		return res.PlayersOnline, ""
	}
	defer rows.Close()
	var vals []int
	for rows.Next() {
		var p int
		if rows.Scan(&p) == nil {
			vals = append(vals, p)
		}
	}
	if len(vals) >= 6 {
		same := true
		for _, v := range vals {
			if v != res.PlayersOnline {
				same = false
				break
			}
		}
		if same {
			return int(float64(res.PlayersOnline) * 0.65), "Подозрительно ровный онлайн"
		}
	}
	return res.PlayersOnline, ""
}

func (s *Store) ListServers(p ListParams) (ListResult, error) {
	if p.Page <= 0 {
		p.Page = 1
	}
	if p.PageSize <= 0 || p.PageSize > 100 {
		p.PageSize = 30
	}

	where := []string{"1=1"}
	var args []any

	if q := strings.TrimSpace(strings.ToLower(p.Query)); q != "" {
		like := "%" + q + "%"
		where = append(where, `(LOWER(s.name) LIKE ? OR LOWER(s.primary_address) LIKE ? OR LOWER(s.motd) LIKE ? OR LOWER(s.description) LIKE ? OR EXISTS (SELECT 1 FROM server_mirrors m WHERE m.server_id = s.id AND LOWER(m.address) LIKE ?))`)
		args = append(args, like, like, like, like, like)
	}
	if tag := strings.TrimSpace(p.Tag); tag != "" {
		where = append(where, `EXISTS (SELECT 1 FROM server_tags st WHERE st.server_id = s.id AND st.tag_slug = ?)`)
		args = append(args, tag)
	}
	if ed := strings.ToLower(strings.TrimSpace(p.Edition)); ed == "java" || ed == "bedrock" {
		where = append(where, `s.edition = ?`)
		args = append(args, ed)
	}
	if reg := strings.ToLower(strings.TrimSpace(p.Region)); reg == "ru" || reg == "global" {
		where = append(where, `s.region = ?`)
		args = append(args, reg)
	}
	if len(p.Slugs) > 0 {
		ph := make([]string, len(p.Slugs))
		for i, sl := range p.Slugs {
			ph[i] = "?"
			args = append(args, sl)
		}
		where = append(where, `s.slug IN (`+strings.Join(ph, ",")+`)`)
	}
	if p.OnlyOnline {
		where = append(where, `s.online = 1`)
	}
	if p.MinPlayers > 0 {
		where = append(where, `s.players_online >= ?`)
		args = append(args, p.MinPlayers)
	}
	if p.MaxPlayers > 0 {
		where = append(where, `s.players_online <= ?`)
		args = append(args, p.MaxPlayers)
	}

	whereSQL := strings.Join(where, " AND ")

	var total int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM servers s WHERE `+whereSQL, args...).Scan(&total); err != nil {
		return ListResult{}, err
	}

	orderSQL := "s.boost_score DESC, s.online DESC, s.fair_players DESC, s.latency_ms ASC"
	switch p.Sort {
	case "online":
		orderSQL = "s.boost_score DESC, s.online DESC, s.players_online DESC, s.latency_ms ASC"
	case "votes":
		orderSQL = "s.boost_score DESC, s.votes_month DESC, s.online DESC, s.fair_players DESC"
	case "latency":
		orderSQL = "s.online DESC, CASE WHEN s.latency_ms <= 0 THEN 99999 ELSE s.latency_ms END ASC, s.fair_players DESC"
	case "mirrors":
		orderSQL = "(SELECT COUNT(*) FROM server_mirrors m WHERE m.server_id = s.id) DESC, s.online DESC, s.fair_players DESC"
	case "newest":
		orderSQL = "s.created_at DESC, s.online DESC"
	}

	offset := (p.Page - 1) * p.PageSize
	query := fmt.Sprintf(`
		SELECT s.id, s.slug, s.name, s.primary_address, s.edition, s.region, s.source,
		       s.resolved_ip, s.connect_port, s.online, s.players_online, s.players_max,
		       s.fair_players, s.fake_flag, s.peak_players, s.version, s.protocol,
		       s.motd, s.motd_html, s.favicon, s.favicon_hash, s.latency_ms,
		       s.checks_total, s.checks_online, s.modded, s.mod_count, s.boost_score,
		       s.votes_total, s.votes_month,
		       s.description, s.website, s.discord, s.telegram, s.vk, s.youtube,
		       s.last_checked_at, s.created_at,
		       (SELECT COUNT(*) FROM server_mirrors m WHERE m.server_id = s.id) AS mirror_count
		FROM servers s
		WHERE %s
		ORDER BY %s
		LIMIT ? OFFSET ?
	`, whereSQL, orderSQL)

	qArgs := append(append([]any{}, args...), p.PageSize, offset)
	rows, err := s.db.Query(query, qArgs...)
	if err != nil {
		return ListResult{}, err
	}
	defer rows.Close()

	items := make([]Server, 0, p.PageSize)
	ids := make([]int64, 0, p.PageSize)
	for rows.Next() {
		srv, err := scanServerRow(rows)
		if err != nil {
			return ListResult{}, err
		}
		items = append(items, srv)
		ids = append(ids, srv.ID)
	}
	_ = rows.Close()

	if len(ids) > 0 {
		tagsMap := s.loadTagsForIDs(ids)
		sparkMap := s.loadSparklinesForIDs(ids)
		for i := range items {
			items[i].Tags = tagsMap[items[i].ID]
			if items[i].Tags == nil {
				items[i].Tags = []TagRef{}
			}
			items[i].Sparkline = sparkMap[items[i].ID]
		}
	}

	totalPages := (total + p.PageSize - 1) / p.PageSize
	if totalPages == 0 {
		totalPages = 1
	}

	return ListResult{
		Items:      items,
		Total:      total,
		Page:       p.Page,
		PageSize:   p.PageSize,
		TotalPages: totalPages,
	}, nil
}

func (s *Store) GetServerBySlug(slug string, includeMirrors bool) (Server, error) {
	var id int64
	err := s.db.QueryRow(`SELECT id FROM servers WHERE slug = ?`, slug).Scan(&id)
	if err != nil {
		return Server{}, err
	}
	return s.GetServerByID(id, includeMirrors)
}

func (s *Store) GetServerByID(id int64, includeMirrors bool) (Server, error) {
	row := s.db.QueryRow(`
		SELECT s.id, s.slug, s.name, s.primary_address, s.edition, s.region, s.source,
		       s.resolved_ip, s.connect_port, s.online, s.players_online, s.players_max,
		       s.fair_players, s.fake_flag, s.peak_players, s.version, s.protocol,
		       s.motd, s.motd_html, s.favicon, s.favicon_hash, s.latency_ms,
		       s.checks_total, s.checks_online, s.modded, s.mod_count, s.boost_score,
		       s.votes_total, s.votes_month,
		       s.description, s.website, s.discord, s.telegram, s.vk, s.youtube,
		       s.last_checked_at, s.created_at,
		       (SELECT COUNT(*) FROM server_mirrors m WHERE m.server_id = s.id) AS mirror_count
		FROM servers s
		WHERE s.id = ?
	`, id)
	srv, err := scanServerRow(row)
	if err != nil {
		return Server{}, err
	}
	tagsMap := s.loadTagsForIDs([]int64{id})
	srv.Tags = tagsMap[id]
	if srv.Tags == nil {
		srv.Tags = []TagRef{}
	}
	if includeMirrors {
		mirrors, _ := s.loadMirrors(id)
		srv.Mirrors = mirrors
	}
	since := time.Now().Add(-24 * time.Hour).Unix()
	var avg sql.NullFloat64
	_ = s.db.QueryRow(`SELECT AVG(players) FROM online_samples WHERE server_id = ? AND ts >= ? AND online = 1`, id, since).Scan(&avg)
	if avg.Valid {
		srv.AvgPlayers24h = int(avg.Float64)
	}
	return srv, nil
}

func (s *Store) GetHistory(serverID int64, rangeKey string) ([]SamplePoint, error) {
	var dur time.Duration
	var bucketSec int64
	switch rangeKey {
	case "7d":
		dur = 7 * 24 * time.Hour
		bucketSec = 3600
	case "30d":
		dur = 30 * 24 * time.Hour
		bucketSec = 6 * 3600
	case "all":
		dur = 90 * 24 * time.Hour
		bucketSec = 12 * 3600
	default:
		dur = 24 * time.Hour
		bucketSec = 0 // raw samples
	}
	since := time.Now().Add(-dur).Unix()

	var rows *sql.Rows
	var err error
	if bucketSec == 0 {
		rows, err = s.db.Query(`
			SELECT ts, players, online, latency_ms
			FROM online_samples
			WHERE server_id = ? AND ts >= ?
			ORDER BY ts ASC
			LIMIT 400
		`, serverID, since)
	} else {
		rows, err = s.db.Query(`
			SELECT (ts / ?) * ? AS bts, CAST(AVG(players) AS INTEGER), MAX(online), CAST(AVG(latency_ms) AS INTEGER)
			FROM online_samples
			WHERE server_id = ? AND ts >= ?
			GROUP BY bts
			ORDER BY bts ASC
			LIMIT 400
		`, bucketSec, bucketSec, serverID, since)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var points []SamplePoint
	for rows.Next() {
		var pt SamplePoint
		var onlineInt int
		if err := rows.Scan(&pt.Timestamp, &pt.Players, &onlineInt, &pt.LatencyMs); err == nil {
			pt.Online = onlineInt == 1
			points = append(points, pt)
		}
	}
	if points == nil {
		points = []SamplePoint{}
	}
	return points, nil
}

func (s *Store) ListTags() ([]TagRef, error) {
	rows, err := s.db.Query(`
		SELECT tag_slug, tag_name, tag_category, COUNT(*) AS cnt
		FROM server_tags
		GROUP BY tag_slug, tag_name, tag_category
		ORDER BY cnt DESC, tag_name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tags := make([]TagRef, 0)
	for rows.Next() {
		var t TagRef
		if err := rows.Scan(&t.Slug, &t.Name, &t.Category, &t.Count); err == nil {
			tags = append(tags, t)
		}
	}
	return tags, nil
}

func (s *Store) GetStats() (Stats, error) {
	var st Stats
	var lastTS sql.NullInt64
	var avgLat sql.NullFloat64
	err := s.db.QueryRow(`
		SELECT
			COUNT(*),
			COALESCE(SUM(CASE WHEN online = 1 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN online = 1 THEN players_online ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN online = 1 THEN fair_players ELSE 0 END), 0),
			COALESCE(SUM(votes_total), 0),
			COALESCE(SUM(CASE WHEN fake_flag != '' THEN 1 ELSE 0 END), 0),
			AVG(CASE WHEN online = 1 AND latency_ms > 0 THEN latency_ms ELSE NULL END),
			MAX(last_checked_at),
			COUNT(DISTINCT source)
		FROM servers
	`).Scan(&st.TotalServers, &st.OnlineServers, &st.TotalPlayers, &st.FairPlayers, &st.TotalVotes, &st.FakeFlagged, &avgLat, &lastTS, &st.SourcesCount)
	if err != nil {
		return st, err
	}
	if avgLat.Valid {
		st.AvgLatencyMs = int(avgLat.Float64)
	}
	if lastTS.Valid && lastTS.Int64 > 0 {
		st.LastCheckedAt = time.Unix(lastTS.Int64, 0).UTC()
	}
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM server_mirrors`).Scan(&st.TotalMirrors)
	if st.TotalMirrors > st.TotalServers {
		st.MirrorsMerged = st.TotalMirrors - st.TotalServers
	}
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM online_samples`).Scan(&st.TotalSamples)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM discovery_queue WHERE state = 'pending'`).Scan(&st.QueuePending)
	return st, nil
}

// VoteServer records a privacy-safe vote (1 vote per voterHash per server per 12h).
func (s *Store) VoteServer(slug, voterHash, nickname string) (VoteResult, error) {
	s.upsertMu.Lock()
	defer s.upsertMu.Unlock()

	var sid int64
	var total, month int
	err := s.db.QueryRow(`SELECT id, votes_total, votes_month FROM servers WHERE slug = ?`, slug).Scan(&sid, &total, &month)
	if err != nil {
		return VoteResult{}, err
	}

	now := time.Now().UTC()
	cooldown := int64(12 * time.Hour / time.Second)
	var lastVoteTS sql.NullInt64
	_ = s.db.QueryRow(`
		SELECT MAX(created_at) FROM server_votes
		WHERE server_id = ? AND voter_hash = ? AND created_at > ?
	`, sid, voterHash, now.Unix()-cooldown).Scan(&lastVoteTS)
	if lastVoteTS.Valid && lastVoteTS.Int64 > 0 {
		return VoteResult{
			VotesTotal:   total,
			VotesMonth:   month,
			NextVoteAt:   time.Unix(lastVoteTS.Int64+cooldown, 0).UTC(),
			AlreadyVoted: true,
		}, nil
	}

	nick := strings.TrimSpace(nickname)
	if len(nick) > 24 {
		nick = nick[:24]
	}
	if _, err := s.db.Exec(`
		INSERT INTO server_votes (server_id, voter_hash, nickname, created_at)
		VALUES (?, ?, ?, ?)
	`, sid, voterHash, nick, now.Unix()); err != nil {
		return VoteResult{}, err
	}
	if _, err := s.db.Exec(`
		UPDATE servers SET votes_total = votes_total + 1, votes_month = votes_month + 1 WHERE id = ?
	`, sid); err != nil {
		return VoteResult{}, err
	}

	return VoteResult{
		VotesTotal: total + 1,
		VotesMonth: month + 1,
		NextVoteAt: now.Add(12 * time.Hour),
	}, nil
}

// CreateBoostRequest saves a server owner's promotion request.
func (s *Store) CreateBoostRequest(addr, plan, contact, comment string) (BoostRequest, error) {
	now := time.Now().UTC()
	res, err := s.db.Exec(`
		INSERT INTO boost_requests (server_address, plan, contact, comment, status, created_at)
		VALUES (?, ?, ?, ?, 'new', ?)
	`, strings.TrimSpace(addr), strings.TrimSpace(plan), strings.TrimSpace(contact), strings.TrimSpace(comment), now.Unix())
	if err != nil {
		return BoostRequest{}, err
	}
	id, _ := res.LastInsertId()
	return BoostRequest{
		ID:            id,
		ServerAddress: strings.TrimSpace(addr),
		Plan:          strings.TrimSpace(plan),
		Contact:       strings.TrimSpace(contact),
		Comment:       strings.TrimSpace(comment),
		Status:        "new",
		CreatedAt:     now,
	}, nil
}

// ListBoostRequests returns recent promotion leads for the site owner (admin-protected).
func (s *Store) ListBoostRequests(limit int) ([]BoostRequest, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.db.Query(`
		SELECT id, server_address, plan, contact, comment, status, created_at
		FROM boost_requests ORDER BY created_at DESC LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]BoostRequest, 0)
	for rows.Next() {
		var r BoostRequest
		var ts int64
		if rows.Scan(&r.ID, &r.ServerAddress, &r.Plan, &r.Contact, &r.Comment, &r.Status, &ts) == nil {
			r.CreatedAt = time.Unix(ts, 0).UTC()
			out = append(out, r)
		}
	}
	return out, nil
}

// SetBoostScore sets promotion priority for a server by slug (admin-protected).
func (s *Store) SetBoostScore(slug string, score int) error {
	if score < 0 {
		score = 0
	}
	res, err := s.db.Exec(`UPDATE servers SET boost_score = ? WHERE slug = ?`, score, slug)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// SetSocials fills empty social/website fields for a server without overwriting existing curated values.
func (s *Store) SetSocials(serverID int64, soc Socials) {
	if soc.Website == "" && soc.Discord == "" && soc.Telegram == "" && soc.VK == "" && soc.YouTube == "" {
		return
	}
	_, _ = s.db.Exec(`
		UPDATE servers SET
			website  = CASE WHEN website = '' AND ? != '' THEN ? ELSE website END,
			discord  = CASE WHEN discord = '' AND ? != '' THEN ? ELSE discord END,
			telegram = CASE WHEN telegram = '' AND ? != '' THEN ? ELSE telegram END,
			vk       = CASE WHEN vk = '' AND ? != '' THEN ? ELSE vk END,
			youtube  = CASE WHEN youtube = '' AND ? != '' THEN ? ELSE youtube END
		WHERE id = ?
	`,
		soc.Website, soc.Website,
		soc.Discord, soc.Discord,
		soc.Telegram, soc.Telegram,
		soc.VK, soc.VK,
		soc.YouTube, soc.YouTube,
		serverID,
	)
}

// CreateSuggestion stores a player/owner update request (socials/description) for moderation.
func (s *Store) CreateSuggestion(slug string, soc Socials, desc, contact string) (ServerSuggestion, error) {
	now := time.Now().UTC()
	res, err := s.db.Exec(`
		INSERT INTO server_suggestions (server_slug, website, discord, telegram, vk, youtube, description, contact, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'new', ?)
	`, slug, soc.Website, soc.Discord, soc.Telegram, soc.VK, soc.YouTube, strings.TrimSpace(desc), strings.TrimSpace(contact), now.Unix())
	if err != nil {
		return ServerSuggestion{}, err
	}
	id, _ := res.LastInsertId()
	return ServerSuggestion{
		ID: id, ServerSlug: slug,
		Website: soc.Website, Discord: soc.Discord, Telegram: soc.Telegram, VK: soc.VK, YouTube: soc.YouTube,
		Description: strings.TrimSpace(desc), Contact: strings.TrimSpace(contact), Status: "new", CreatedAt: now,
	}, nil
}

// ListSuggestions returns pending owner/player edit suggestions (admin-protected).
func (s *Store) ListSuggestions(limit int) ([]ServerSuggestion, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.db.Query(`
		SELECT id, server_slug, website, discord, telegram, vk, youtube, description, contact, status, created_at
		FROM server_suggestions ORDER BY created_at DESC LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]ServerSuggestion, 0)
	for rows.Next() {
		var it ServerSuggestion
		var ts int64
		if rows.Scan(&it.ID, &it.ServerSlug, &it.Website, &it.Discord, &it.Telegram, &it.VK, &it.YouTube, &it.Description, &it.Contact, &it.Status, &ts) == nil {
			it.CreatedAt = time.Unix(ts, 0).UTC()
			out = append(out, it)
		}
	}
	return out, nil
}

// EnqueueCandidates inserts candidate hosts into the persistent discovery_queue (skips already-known mirrors/hosts).
func (s *Store) EnqueueCandidates(items []QueueCandidate) (added int) {
	if len(items) == 0 {
		return 0
	}
	now := time.Now().UTC().Unix()
	tx, err := s.db.Begin()
	if err != nil {
		return 0
	}
	stmt, err := tx.Prepare(`
		INSERT OR IGNORE INTO discovery_queue (
			address, name, region, edition, source, description, website, discord, telegram, vk, youtube, tags_csv, state, tries, last_try_at, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'pending', 0, 0, ?)
	`)
	if err != nil {
		_ = tx.Rollback()
		return 0
	}
	defer stmt.Close()
	for _, c := range items {
		addr := strings.ToLower(strings.TrimSpace(c.Address))
		if addr == "" {
			continue
		}
		res, ierr := stmt.Exec(addr, c.Name, c.Region, c.Edition, c.Source, c.Description, c.Website, c.Discord, c.Telegram, c.VK, c.YouTube, c.TagsCSV, now)
		if ierr == nil {
			if n, _ := res.RowsAffected(); n > 0 {
				added++
			}
		}
	}
	_ = tx.Commit()
	return added
}

// DequeueCandidates fetches pending candidate hosts ready to be pinged.
func (s *Store) DequeueCandidates(limit int) ([]QueueCandidate, error) {
	if limit <= 0 {
		limit = 60
	}
	rows, err := s.db.Query(`
		SELECT address, name, region, edition, source, description, website, discord, telegram, vk, youtube, tags_csv, tries
		FROM discovery_queue
		WHERE state = 'pending' AND tries < 2
		ORDER BY CASE WHEN region = 'ru' THEN 0 ELSE 1 END, tries ASC, created_at ASC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []QueueCandidate
	for rows.Next() {
		var c QueueCandidate
		if rows.Scan(&c.Address, &c.Name, &c.Region, &c.Edition, &c.Source, &c.Description, &c.Website, &c.Discord, &c.Telegram, &c.VK, &c.YouTube, &c.TagsCSV, &c.Tries) == nil {
			out = append(out, c)
		}
	}
	return out, nil
}

// MarkQueueResult marks a candidate as done (online) or failed/retried (offline).
func (s *Store) MarkQueueResult(address string, online bool) {
	now := time.Now().UTC().Unix()
	if online {
		_, _ = s.db.Exec(`UPDATE discovery_queue SET state = 'done', tries = tries + 1, last_try_at = ? WHERE address = ?`, now, address)
		return
	}
	_, _ = s.db.Exec(`
		UPDATE discovery_queue
		SET tries = tries + 1,
		    last_try_at = ?,
		    state = CASE WHEN tries + 1 >= 2 THEN 'offline' ELSE 'pending' END
		WHERE address = ?
	`, now, address)
}

// GetSimilarServers returns online servers sharing gameplay mode tags with the given server.
func (s *Store) GetSimilarServers(serverID int64, limit int) ([]Server, error) {
	if limit <= 0 || limit > 12 {
		limit = 6
	}
	rows, err := s.db.Query(`
		SELECT s.id, s.slug, s.name, s.primary_address, s.edition, s.region, s.source,
		       s.resolved_ip, s.connect_port, s.online, s.players_online, s.players_max,
		       s.fair_players, s.fake_flag, s.peak_players, s.version, s.protocol,
		       s.motd, s.motd_html, s.favicon, s.favicon_hash, s.latency_ms,
		       s.checks_total, s.checks_online, s.modded, s.mod_count, s.boost_score,
		       s.votes_total, s.votes_month,
		       s.description, s.website, s.discord, s.telegram, s.vk, s.youtube,
		       s.last_checked_at, s.created_at,
		       (SELECT COUNT(*) FROM server_mirrors m WHERE m.server_id = s.id) AS mirror_count
		FROM servers s
		WHERE s.id != ? AND s.online = 1
		  AND EXISTS (
		    SELECT 1 FROM server_tags st1
		    JOIN server_tags st2 ON st1.tag_slug = st2.tag_slug
		    WHERE st1.server_id = ? AND st2.server_id = s.id
		      AND st1.tag_slug NOT IN ('java', 'bedrock', 'crossplay')
		  )
		ORDER BY (
		  SELECT COUNT(*) FROM server_tags st1
		  JOIN server_tags st2 ON st1.tag_slug = st2.tag_slug
		  WHERE st1.server_id = ? AND st2.server_id = s.id
		    AND st1.tag_slug NOT IN ('java', 'bedrock', 'crossplay')
		) DESC, s.fair_players DESC
		LIMIT ?
	`, serverID, serverID, serverID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Server, 0, limit)
	ids := make([]int64, 0, limit)
	for rows.Next() {
		srv, err := scanServerRow(rows)
		if err == nil {
			items = append(items, srv)
			ids = append(ids, srv.ID)
		}
	}
	if len(ids) > 0 {
		tm := s.loadTagsForIDs(ids)
		for i := range items {
			items[i].Tags = tm[items[i].ID]
		}
	}
	return items, nil
}

// GetCollections returns curated dynamic collections with live stats and preview icons.
func (s *Store) GetCollections() []CollectionCard {
	defs := []struct {
		key, title, subtitle, filterQuery, whereSQL, orderSQL string
	}{
		{"ru-top", "Топ России и СНГ", "Самые активные русскоязычные проекты прямо сейчас", "region=ru&sort=fair", "region = 'ru' AND online = 1", "fair_players DESC"},
		{"low-ping", "Минимальный пинг", "Быстрый отклик без лагов и задержек", "sort=latency&online=1", "online = 1 AND latency_ms > 0 AND latency_ms <= 50", "latency_ms ASC, fair_players DESC"},
		{"anarchy-grief", "Анархия и Гриф", "Рейды, кланы, ивенты и динамичное PvP", "tag=anarchy", "online = 1 AND EXISTS (SELECT 1 FROM server_tags st WHERE st.server_id = servers.id AND st.tag_slug IN ('anarchy','grief'))", "fair_players DESC"},
		{"smp-vanilla", "SMP и Ванильные", "Спокойное выживание с комьюнити и без лишнего доната", "tag=smp", "online = 1 AND EXISTS (SELECT 1 FROM server_tags st WHERE st.server_id = servers.id AND st.tag_slug IN ('smp','vanilla'))", "fair_players DESC"},
		{"modded", "С модами и RPG", "Cobblemon, техносборки и авторские миры", "tag=modded", "online = 1 AND EXISTS (SELECT 1 FROM server_tags st WHERE st.server_id = servers.id AND st.tag_slug IN ('modded','cobblemon','rpg'))", "fair_players DESC"},
		{"bedrock", "Bedrock (телефон и ПК)", "Кроссплей-сервера и проекты для Bedrock Edition", "edition=bedrock", "online = 1 AND edition = 'bedrock'", "fair_players DESC"},
		{"networks", "Крупные сети", "Большие проекты с несколькими адресами входа", "sort=mirrors", "online = 1 AND (SELECT COUNT(*) FROM server_mirrors m WHERE m.server_id = servers.id) >= 2", "(SELECT COUNT(*) FROM server_mirrors m WHERE m.server_id = servers.id) DESC, fair_players DESC"},
		{"fresh", "Недавно добавлены", "Новые живые сервера, найденные в каталоге", "sort=newest", "online = 1", "created_at DESC, fair_players DESC"},
	}

	out := make([]CollectionCard, 0, len(defs))
	for _, d := range defs {
		c := CollectionCard{
			Key: d.key, Title: d.title, Subtitle: d.subtitle, FilterQuery: d.filterQuery,
			PreviewIcons: []string{}, PreviewNames: []string{},
		}
		_ = s.db.QueryRow(fmt.Sprintf(`SELECT COUNT(*), COALESCE(SUM(fair_players), 0) FROM servers WHERE %s`, d.whereSQL)).Scan(&c.ServerCount, &c.PlayersTotal)
		if c.ServerCount == 0 {
			continue
		}
		rows, err := s.db.Query(fmt.Sprintf(`SELECT name, favicon FROM servers WHERE %s ORDER BY %s LIMIT 3`, d.whereSQL, d.orderSQL))
		if err == nil {
			for rows.Next() {
				var name, fav string
				if rows.Scan(&name, &fav) == nil {
					c.PreviewNames = append(c.PreviewNames, name)
					c.PreviewIcons = append(c.PreviewIcons, fav)
				}
			}
			_ = rows.Close()
		}
		out = append(out, c)
	}
	return out
}

type PollTarget struct {
	ID      int64
	Address string
	Edition string
	Name    string
	Region  string
	Source  string
}

// GetServersDueForPoll returns servers ordered by oldest check time using tiered intervals
// so thousands of servers stay fresh on a single modest VPS.
func (s *Store) GetServersDueForPoll(limit int) ([]PollTarget, error) {
	now := time.Now().UTC().Unix()
	rows, err := s.db.Query(`
		SELECT id, primary_address, edition, name, region, source
		FROM servers
		WHERE (online = 1 AND players_online >= 100 AND ? - last_checked_at >= 180)
		   OR (online = 1 AND players_online >= 10 AND players_online < 100 AND ? - last_checked_at >= 600)
		   OR (online = 1 AND players_online >= 1 AND players_online < 10 AND ? - last_checked_at >= 1200)
		   OR (online = 1 AND players_online = 0 AND ? - last_checked_at >= 3600)
		   OR (online = 0 AND ? - last_checked_at >= 21600)
		ORDER BY
			CASE WHEN online = 1 AND players_online >= 100 THEN 0
			     WHEN online = 1 AND players_online >= 10 THEN 1
			     WHEN online = 1 THEN 2 ELSE 3 END ASC,
			last_checked_at ASC
		LIMIT ?
	`, now, now, now, now, now, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PollTarget
	for rows.Next() {
		var t PollTarget
		if err := rows.Scan(&t.ID, &t.Address, &t.Edition, &t.Name, &t.Region, &t.Source); err == nil {
			out = append(out, t)
		}
	}
	return out, nil
}

// GetAllSlugs returns all server slugs and last_checked_at timestamps for sitemap.xml.
func (s *Store) GetAllSlugs() ([]struct {
	Slug string
	TS   int64
}, error) {
	rows, err := s.db.Query(`SELECT slug, last_checked_at FROM servers ORDER BY online DESC, fair_players DESC LIMIT 50000`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var res []struct {
		Slug string
		TS   int64
	}
	for rows.Next() {
		var item struct {
			Slug string
			TS   int64
		}
		if rows.Scan(&item.Slug, &item.TS) == nil {
			res = append(res, item)
		}
	}
	return res, nil
}

// PruneOldSamples keeps raw history for 7 days so SQLite stays tiny on a budget VPS.
func (s *Store) PruneOldSamples() {
	cutoff := time.Now().Add(-30 * 24 * time.Hour).Unix()
	_, _ = s.db.Exec(`DELETE FROM online_samples WHERE ts < ?`, cutoff)
}

func (s *Store) loadTagsForIDs(ids []int64) map[int64][]TagRef {
	res := make(map[int64][]TagRef, len(ids))
	if len(ids) == 0 {
		return res
	}
	ph := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		ph[i] = "?"
		args[i] = id
	}
	rows, err := s.db.Query(fmt.Sprintf(`
		SELECT server_id, tag_slug, tag_name, tag_category
		FROM server_tags
		WHERE server_id IN (%s)
		ORDER BY tag_category ASC, tag_name ASC
	`, strings.Join(ph, ",")), args...)
	if err != nil {
		return res
	}
	defer rows.Close()
	for rows.Next() {
		var sid int64
		var t TagRef
		if rows.Scan(&sid, &t.Slug, &t.Name, &t.Category) == nil {
			res[sid] = append(res[sid], t)
		}
	}
	return res
}

func (s *Store) loadSparklinesForIDs(ids []int64) map[int64][]int {
	res := make(map[int64][]int, len(ids))
	if len(ids) == 0 {
		return res
	}
	since := time.Now().Add(-24 * time.Hour).Unix()
	for _, id := range ids {
		rows, err := s.db.Query(`
			SELECT players FROM online_samples
			WHERE server_id = ? AND ts >= ?
			ORDER BY ts DESC LIMIT 20
		`, id, since)
		if err != nil {
			continue
		}
		var pts []int
		for rows.Next() {
			var p int
			if rows.Scan(&p) == nil {
				pts = append(pts, p)
			}
		}
		_ = rows.Close()
		// Reverse into chronological order
		for l, r := 0, len(pts)-1; l < r; l, r = l+1, r-1 {
			pts[l], pts[r] = pts[r], pts[l]
		}
		res[id] = pts
	}
	return res
}

func (s *Store) loadMirrors(serverID int64) ([]Mirror, error) {
	rows, err := s.db.Query(`
		SELECT address, edition, resolved_ip, connect_port, is_primary, source, last_seen_at
		FROM server_mirrors
		WHERE server_id = ?
		ORDER BY is_primary DESC, address ASC
	`, serverID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Mirror
	for rows.Next() {
		var m Mirror
		var isPrimaryInt int
		var ts int64
		if rows.Scan(&m.Address, &m.Edition, &m.ResolvedIP, &m.ConnectPort, &isPrimaryInt, &m.Source, &ts) == nil {
			m.IsPrimary = isPrimaryInt == 1
			if ts > 0 {
				m.LastSeenAt = time.Unix(ts, 0).UTC()
			}
			out = append(out, m)
		}
	}
	return out, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanServerRow(r rowScanner) (Server, error) {
	var srv Server
	var onlineInt, moddedInt int
	var lastTS, createdTS int64
	err := r.Scan(
		&srv.ID, &srv.Slug, &srv.Name, &srv.PrimaryAddress, &srv.Edition, &srv.Region, &srv.Source,
		&srv.ResolvedIP, &srv.ConnectPort, &onlineInt, &srv.PlayersOnline, &srv.PlayersMax,
		&srv.FairPlayers, &srv.FakeFlag, &srv.PeakPlayers, &srv.Version, &srv.Protocol,
		&srv.MOTD, &srv.MOTDHTML, &srv.Favicon, &srv.FaviconHash, &srv.LatencyMs,
		&srv.ChecksTotal, &srv.ChecksOnline, &moddedInt, &srv.ModCount, &srv.BoostScore,
		&srv.VotesTotal, &srv.VotesMonth,
		&srv.Description, &srv.Website, &srv.Discord, &srv.Telegram, &srv.VK, &srv.YouTube,
		&lastTS, &createdTS, &srv.MirrorCount,
	)
	if err != nil {
		return Server{}, err
	}
	srv.Online = onlineInt == 1
	srv.Modded = moddedInt == 1
	if lastTS > 0 {
		srv.LastCheckedAt = time.Unix(lastTS, 0).UTC()
	}
	if createdTS > 0 {
		srv.CreatedAt = time.Unix(createdTS, 0).UTC()
	}
	if srv.ChecksTotal > 0 {
		srv.UptimePct = float64(srv.ChecksOnline) * 100 / float64(srv.ChecksTotal)
	}
	return srv, nil
}

func (s *Store) uniqueSlug(base string) string {
	if base == "" {
		base = "server"
	}
	candidate := base
	for i := 2; i < 100; i++ {
		var exists int
		err := s.db.QueryRow(`SELECT 1 FROM servers WHERE slug = ?`, candidate).Scan(&exists)
		if errors.Is(err, sql.ErrNoRows) {
			return candidate
		}
		candidate = fmt.Sprintf("%s-%d", base, i)
	}
	return fmt.Sprintf("%s-%d", base, time.Now().Unix())
}

var nonAlnumRe = regexp.MustCompile(`[^a-z0-9]+`)

var cyrillicTranslit = map[rune]string{
	'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'е': "e", 'ё': "e",
	'ж': "zh", 'з': "z", 'и': "i", 'й': "y", 'к': "k", 'л': "l", 'м': "m",
	'н': "n", 'о': "o", 'п': "p", 'р': "r", 'с': "s", 'т': "t", 'у': "u",
	'ф': "f", 'х': "h", 'ц': "ts", 'ч': "ch", 'ш': "sh", 'щ': "sch", 'ъ': "",
	'ы': "y", 'ь': "", 'э': "e", 'ю': "yu", 'я': "ya",
}

func slugify(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		if tr, ok := cyrillicTranslit[r]; ok {
			b.WriteString(tr)
		} else if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if r < 128 {
				b.WriteRune(r)
			}
		} else {
			b.WriteByte('-')
		}
	}
	out := nonAlnumRe.ReplaceAllString(b.String(), "-")
	out = strings.Trim(out, "-")
	if len(out) > 48 {
		out = strings.Trim(out[:48], "-")
	}
	return out
}

func cleanServerName(hint, host, motd string) string {
	if h := strings.TrimSpace(hint); h != "" {
		return h
	}
	parts := strings.Split(host, ".")
	if len(parts) >= 2 {
		base := parts[len(parts)-2]
		if len(parts) >= 3 && (base == "co" || base == "com" || base == "org") {
			base = parts[len(parts)-3]
		}
		if len(base) >= 3 && base != "play" && base != "mc" && base != "top" {
			return strings.ToUpper(base[:1]) + base[1:]
		}
	}
	return host
}

func computeMOTDSig(motd string) string {
	norm := strings.ToLower(strings.TrimSpace(motd))
	if len(norm) < 16 {
		return ""
	}
	// Ignore generic default / hibernating / offline proxy MOTDs so unrelated servers don't merge.
	generic := []string{
		"a minecraft server",
		"server is offline",
		"join to start it",
		"powered by falix",
		"powered by aternos",
		"сервер недоступен",
		"сервер выключен",
		"включите сервер",
		"this server is offline",
		"hibernating",
		"servidor de minecraft",
		"servidor desligado",
		"servidor offline",
		"venha jogar conosco",
	}
	for _, g := range generic {
		if strings.Contains(norm, g) {
			return ""
		}
	}
	var cleaned strings.Builder
	for _, r := range norm {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			cleaned.WriteRune(r)
		}
	}
	s := cleaned.String()
	if len(s) < 14 {
		return ""
	}
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:8])
}

func rootDomain(host string) string {
	host = strings.Trim(strings.ToLower(host), ".")
	parts := strings.Split(host, ".")
	if len(parts) < 2 {
		return ""
	}
	if len(parts) == 2 {
		return host
	}
	return parts[len(parts)-2] + "." + parts[len(parts)-1]
}

func isSharedHostingDomain(root string) bool {
	switch root {
	case "aternos.me", "exaroton.me", "falixsrv.me", "falix.gg", "falix.pro", "mcsh.gg", "pickme.cloud",
		"minehut.gg", "mcpro.co", "shockbyte.com", "apexmc.co",
		"duckdns.org", "no-ip.org", "ddns.net",
		"joinserver.ru", "joinserver.xyz", "mcmod.ru", "gomc.fun", "gomc.me", "20tps.ru", "ru-mc.ru",
		"serv.nu", "mine.bz", "bedrock.network", "ploudos.me", "holy.gg",
		"bedhosting.com.br", "hostmine.com.br", "minehost.com.br", "reishost.com.br", "enxadahost.com":
		return true
	}
	return false
}

func isSharedProxyIP(ip string) bool {
	// Cloudflare / TCPShield-style anycast/shared proxy ranges change or multiplex multiple unrelated domains.
	return strings.HasPrefix(ip, "172.65.") || strings.HasPrefix(ip, "104.16.") || strings.HasPrefix(ip, "104.17.") || strings.HasPrefix(ip, "104.18.") || strings.HasPrefix(ip, "104.19.")
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func absInt(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
