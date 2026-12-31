package indexer

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"

	"mcmon/internal/mcping"
	"mcmon/internal/store"
)

// Candidate represents a server discovered from a public open directory or dataset.
type Candidate struct {
	Address     string
	Name        string
	Region      string // ru | global
	Edition     string // java | bedrock | auto
	Source      string
	Description string
	Website     string
	Discord     string
	Telegram    string
	VK          string
	YouTube     string
	Tags        []string
	Priority    bool
}

// DiscoverSummary reports the outcome of a multi-source discovery run.
type DiscoverSummary struct {
	Discovered int `json:"discovered"`
	Queued     int `json:"queued"`
	Checked    int `json:"checked"`
	Online     int `json:"online"`
	Created    int `json:"created"`
	Merged     int `json:"merged"`
	Updated    int `json:"updated"`
	DurationMs int `json:"durationMs"`
}

var (
	openHTTPClient = &http.Client{Timeout: 12 * time.Second}

	mineservCopyRe  = regexp.MustCompile(`class="clipboard-copy[^"]*"[^>]*>\s*<span[^>]*>\s*([a-zA-Z0-9._:-]+)\s*</span>`)
	tmonCopyRe      = regexp.MustCompile(`class="[^"]*copy[^"]*"[^>]*>\s*([a-zA-Z0-9._:-]{4,60})\s*<`)
	mcServeraHostRe = regexp.MustCompile(`class="sel-host"[^>]*>\s*([a-zA-Z0-9._:-]{4,60})\s*<`)
	dataIPAttrRe    = regexp.MustCompile(`data-(?:clipboard-text|ip|address|server-ip|copy|host)="([a-zA-Z0-9._:-]{4,60})"`)
	buzzCopyRe      = regexp.MustCompile(`copyIP\('([a-zA-Z0-9._:-]{4,60})'`)
	mclistValRe     = regexp.MustCompile(`class="server-address"[^>]*value="([a-zA-Z0-9._:-]{4,60})"`)
)

// OpenDatasetURLs points to MIT-licensed open Minecraft server seed lists on GitHub.
var OpenDatasetURLs = []struct {
	Name   string
	URL    string
	Region string
}{
	{"census-global", "https://raw.githubusercontent.com/lucaazalim/minecraft-server-census/main/data/seeds/global.txt", "global"},
	{"census-namemc", "https://raw.githubusercontent.com/lucaazalim/minecraft-server-census/main/data/seeds/namemc.txt", "global"},
	{"census-brazil", "https://raw.githubusercontent.com/lucaazalim/minecraft-server-census/main/data/seeds/brazil.txt", "global"},
}

// HarvestAllSources collects unique candidate hosts from all open public sources (strictly respecting 403/429).
func (idx *Indexer) HarvestAllSources(ctx context.Context, ruPages, topgPages int, includeGlobal bool) ([]Candidate, []Candidate) {
	seen := make(map[string]bool)
	var priority, bulk []Candidate

	add := func(c Candidate) {
		addr := strings.ToLower(strings.TrimSpace(c.Address))
		if _, _, _, ok := mcping.ParseAddress(addr); !ok {
			return
		}
		if seen[addr] {
			return
		}
		seen[addr] = true
		c.Address = addr
		if c.Priority {
			priority = append(priority, c)
		} else {
			bulk = append(bulk, c)
		}
	}

	// 1. Curated priority list (top RU/global/Bedrock networks with descriptions)
	for _, s := range OpenSeedList {
		add(Candidate{
			Address: s.Address, Name: s.Name, Region: s.Region, Edition: s.Edition, Source: s.Source,
			Description: s.Description, Website: s.Website, Tags: s.Tags, Priority: true,
		})
	}

	// 2. Birdflop Public Server List API v2 (official JSON API, websites + Discord links + Java & Bedrock!)
	if includeGlobal {
		for _, c := range fetchBirdflopAPI(ctx) {
			add(c)
		}
		// 3. Mojang's findmcserver.com official public API (Java + Bedrock + descriptions!)
		for _, c := range fetchFindMCServerAPI(ctx) {
			add(c)
		}
	}

	// 4. Public Russian catalog: mineserv.top/?p=1..N
	if ruPages > 0 {
		for p := 1; p <= ruPages; p++ {
			if ctx.Err() != nil {
				break
			}
			url := fmt.Sprintf("https://mineserv.top/?p=%d", p)
			body, status, err := fetchPublicPage(ctx, url)
			if err != nil || status != http.StatusOK {
				break
			}
			found := extractHosts(body, mineservCopyRe)
			if len(found) == 0 {
				break
			}
			for _, h := range found {
				add(Candidate{Address: h, Region: "ru", Edition: "java", Source: "mineserv-top"})
			}
			sleepPolite(ctx, 350*time.Millisecond)
		}

		// 5. Public Russian catalog: tmonitoring.com/page/1..N/
		for p := 1; p <= ruPages+4; p++ {
			if ctx.Err() != nil {
				break
			}
			url := fmt.Sprintf("https://tmonitoring.com/page/%d/", p)
			if p == 1 {
				url = "https://tmonitoring.com/"
			}
			body, status, err := fetchPublicPage(ctx, url)
			if err != nil || status != http.StatusOK {
				break
			}
			found := extractHosts(body, tmonCopyRe)
			if len(found) == 0 {
				break
			}
			for _, h := range found {
				add(Candidate{Address: h, Region: "ru", Edition: "java", Source: "tmonitoring"})
			}
			sleepPolite(ctx, 350*time.Millisecond)
		}

		// 6. Public Russian catalog: mc-servera.net/page/1..N
		for p := 1; p <= ruPages; p++ {
			if ctx.Err() != nil {
				break
			}
			url := fmt.Sprintf("https://mc-servera.net/page/%d", p)
			if p == 1 {
				url = "https://mc-servera.net/"
			}
			body, status, err := fetchPublicPage(ctx, url)
			if err != nil || status != http.StatusOK {
				break
			}
			found := extractHosts(body, mcServeraHostRe)
			if len(found) == 0 {
				break
			}
			for _, h := range found {
				add(Candidate{Address: h, Region: "ru", Edition: "java", Source: "mc-servera"})
			}
			sleepPolite(ctx, 350*time.Millisecond)
		}
	}

	// 7. Open global catalogs (topg.org up to 240 pages, minecraft.buzz, minecraftlist.org)
	if includeGlobal {
		if topgPages > 0 {
			for p := 1; p <= topgPages; p++ {
				if ctx.Err() != nil {
					break
				}
				url := fmt.Sprintf("https://topg.org/minecraft-servers/page/%d", p)
				if p == 1 {
					url = "https://topg.org/minecraft-servers/"
				}
				body, status, err := fetchPublicPage(ctx, url)
				if err != nil || status != http.StatusOK {
					break
				}
				found := extractHosts(body, dataIPAttrRe)
				if len(found) == 0 {
					break
				}
				for _, h := range found {
					add(Candidate{Address: h, Region: "global", Edition: "java", Source: "topg-org"})
				}
				sleepPolite(ctx, 280*time.Millisecond)
			}
		}

		if body, status, err := fetchPublicPage(ctx, "https://minecraft.buzz/"); err == nil && status == http.StatusOK {
			for _, h := range extractHosts(body, buzzCopyRe) {
				add(Candidate{Address: h, Region: "global", Edition: "java", Source: "minecraft-buzz"})
			}
		}
		if body, status, err := fetchPublicPage(ctx, "https://minecraftlist.org/"); err == nil && status == http.StatusOK {
			for _, h := range extractHosts(body, mclistValRe) {
				add(Candidate{Address: h, Region: "global", Edition: "java", Source: "minecraftlist-org"})
			}
		}

		// 8. MIT-licensed open server lists from GitHub
		for _, ds := range OpenDatasetURLs {
			if ctx.Err() != nil {
				break
			}
			body, status, err := fetchPublicPage(ctx, ds.URL)
			if err != nil || status != http.StatusOK {
				continue
			}
			for _, c := range parseSeedText(body, ds.Name, ds.Region) {
				add(c)
			}
		}
	}

	return priority, bulk
}

// DiscoverFromOpenSources gathers candidates from all public sources, pings them concurrently,
// extracts social links, and stores online servers with smart mirror merging.
// Remaining unpinged or extra discovered hosts can also be enqueued into discovery_queue via EnqueueOnly.
func (idx *Indexer) DiscoverFromOpenSources(ctx context.Context, ruPages int, includeGlobal bool) DiscoverSummary {
	return idx.DiscoverExtended(ctx, ruPages, 35, includeGlobal, true)
}

// DiscoverExtended lets callers control topg depth and whether extra hosts are stored in the persistent queue.
func (idx *Indexer) DiscoverExtended(ctx context.Context, ruPages, topgPages int, includeGlobal, sweepNow bool) DiscoverSummary {
	start := time.Now()
	idx.mu.Lock()
	if idx.running {
		idx.mu.Unlock()
		return DiscoverSummary{}
	}
	idx.running = true
	idx.status.Running = true
	idx.status.ActiveTask = "Сбор серверов из открытых источников"
	idx.mu.Unlock()

	defer func() {
		idx.mu.Lock()
		idx.running = false
		idx.status.Running = false
		idx.status.ActiveTask = ""
		idx.status.LastRunAt = time.Now().UTC()
		idx.status.TotalRuns++
		idx.mu.Unlock()
	}()

	priorityCandidates, bulkCandidates := idx.HarvestAllSources(ctx, ruPages, topgPages, includeGlobal)
	totalDiscovered := len(priorityCandidates) + len(bulkCandidates)
	log.Printf("discovery harvested %d unique candidate hosts (%d priority, %d bulk)", totalDiscovered, len(priorityCandidates), len(bulkCandidates))

	// Persist all discovered hosts into discovery_queue so the VPS can keep expanding over time!
	qItems := make([]store.QueueCandidate, 0, totalDiscovered)
	for _, c := range append(append([]Candidate{}, priorityCandidates...), bulkCandidates...) {
		qItems = append(qItems, store.QueueCandidate{
			Address: c.Address, Name: c.Name, Region: c.Region, Edition: c.Edition, Source: c.Source,
			Description: c.Description, Website: c.Website, Discord: c.Discord, Telegram: c.Telegram,
			VK: c.VK, YouTube: c.YouTube, TagsCSV: strings.Join(c.Tags, ","),
		})
	}
	queued := idx.store.EnqueueCandidates(qItems)

	summary := DiscoverSummary{
		Discovered: totalDiscovered,
		Queued:     queued,
	}

	if sweepNow {
		workers := idx.workers
		if workers < 32 {
			workers = 48
		}
		var checked, online, created, merged, updated atomic.Int64
		runBatch := func(batch []Candidate, poolSize int, timeout time.Duration) {
			if len(batch) == 0 {
				return
			}
			if poolSize > len(batch) {
				poolSize = len(batch)
			}
			jobs := make(chan Candidate, len(batch))
			for _, c := range batch {
				jobs <- c
			}
			close(jobs)

			var wg sync.WaitGroup
			for i := 0; i < poolSize; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for c := range jobs {
						if ctx.Err() != nil {
							return
						}
						outcome, ok := idx.pingAndSaveCandidate(ctx, c, timeout)
						checked.Add(1)
						if !ok {
							idx.store.MarkQueueResult(c.Address, false)
							continue
						}
						online.Add(1)
						idx.store.MarkQueueResult(c.Address, true)
						if outcome.Created {
							created.Add(1)
						} else if outcome.MergedMirror {
							merged.Add(1)
						} else {
							updated.Add(1)
						}
					}
				}()
			}
			wg.Wait()
		}

		runBatch(priorityCandidates, 16, 4500*time.Millisecond)
		runBatch(bulkCandidates, workers, 2600*time.Millisecond)

		summary.Checked = int(checked.Load())
		summary.Online = int(online.Load())
		summary.Created = int(created.Load())
		summary.Merged = int(merged.Load())
		summary.Updated = int(updated.Load())
	}

	summary.DurationMs = int(time.Since(start).Milliseconds())
	idx.mu.Lock()
	idx.status.LastRunFound = summary.Checked
	idx.status.LastRunOnline = summary.Online
	idx.status.LastRunMerged = summary.Merged
	idx.mu.Unlock()

	log.Printf("discovery done in %dms: discovered=%d queued=%d online=%d created=%d merged=%d updated=%d",
		summary.DurationMs, summary.Discovered, summary.Queued, summary.Online, summary.Created, summary.Merged, summary.Updated)
	return summary
}

// DrainQueue gently pings a small batch of queued candidates during background polling ticks (VPS-safe!).
func (idx *Indexer) DrainQueue(ctx context.Context, limit int) (checked, online, created int) {
	items, err := idx.store.DequeueCandidates(limit)
	if err != nil || len(items) == 0 {
		return 0, 0, 0
	}
	workers := idx.workers
	if workers > 24 {
		workers = 24
	}
	if len(items) < workers {
		workers = len(items)
	}
	jobs := make(chan store.QueueCandidate, len(items))
	for _, it := range items {
		jobs <- it
	}
	close(jobs)

	var chk, on, cr atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for q := range jobs {
				if ctx.Err() != nil {
					return
				}
				var tags []string
				if q.TagsCSV != "" {
					tags = strings.Split(q.TagsCSV, ",")
				}
				c := Candidate{
					Address: q.Address, Name: q.Name, Region: q.Region, Edition: q.Edition, Source: q.Source,
					Description: q.Description, Website: q.Website, Discord: q.Discord, Telegram: q.Telegram,
					VK: q.VK, YouTube: q.YouTube, Tags: tags,
				}
				outcome, ok := idx.pingAndSaveCandidate(ctx, c, 2800*time.Millisecond)
				chk.Add(1)
				idx.store.MarkQueueResult(q.Address, ok)
				if ok {
					on.Add(1)
					if outcome.Created {
						cr.Add(1)
					}
				}
			}
		}()
	}
	wg.Wait()
	return int(chk.Load()), int(on.Load()), int(cr.Load())
}

func (idx *Indexer) pingAndSaveCandidate(ctx context.Context, c Candidate, timeout time.Duration) (store.UpsertOutcome, bool) {
	ed := c.Edition
	if ed == "" {
		ed = "java"
	}
	res := mcping.Ping(ctx, c.Address, ed, timeout)
	if !res.Online {
		return store.UpsertOutcome{}, false
	}

	region := c.Region
	if region == "" {
		region = detectRegion(res.Host, res.MOTD)
	} else if region == "global" && hasCyrillic(res.MOTD) {
		region = "ru"
	}

	soc := ExtractSocials(store.Socials{
		Website: c.Website, Discord: c.Discord, Telegram: c.Telegram, VK: c.VK, YouTube: c.YouTube,
	}, res.MOTD, c.Description)

	tags := ClassifyTags(res, c.Name, c.Description, c.Tags)
	outcome, err := idx.store.UpsertFromPing(res, c.Name, region, c.Source, c.Description, soc.Website, tags)
	if err != nil {
		return store.UpsertOutcome{}, false
	}
	idx.store.SetSocials(outcome.Server.ID, soc)
	return outcome, true
}

func fetchBirdflopAPI(ctx context.Context) []Candidate {
	var out []Candidate
	for page := 1; page <= 12; page++ {
		if ctx.Err() != nil {
			break
		}
		url := fmt.Sprintf("https://birdflop.com/api/v2/servers?page=%d&perPage=100", page)
		body, status, err := fetchPublicPage(ctx, url)
		if err != nil || status != http.StatusOK {
			break
		}
		var payload struct {
			Servers []struct {
				Name             string   `json:"name"`
				ShortDescription string   `json:"shortDescription"`
				Edition          string   `json:"edition"`
				Website          string   `json:"website"`
				Discord          string   `json:"discord"`
				Tags             []string `json:"tags"`
				Java             *struct {
					Host string `json:"host"`
					Port int    `json:"port"`
				} `json:"java"`
				Bedrock *struct {
					Host string `json:"host"`
					Port int    `json:"port"`
				} `json:"bedrock"`
			} `json:"servers"`
		}
		if json.Unmarshal([]byte(body), &payload) != nil || len(payload.Servers) == 0 {
			break
		}
		for _, s := range payload.Servers {
			desc := strings.TrimSpace(s.ShortDescription)
			if len(desc) > 280 {
				desc = desc[:280]
			}
			var lowerTags []string
			for _, t := range s.Tags {
				lowerTags = append(lowerTags, strings.ToLower(t))
			}
			if s.Java != nil && s.Java.Host != "" {
				addr := s.Java.Host
				if s.Java.Port > 0 && s.Java.Port != 25565 {
					addr = fmt.Sprintf("%s:%d", s.Java.Host, s.Java.Port)
				}
				out = append(out, Candidate{
					Address: addr, Name: s.Name, Region: "global", Edition: "java",
					Source: "birdflop-api", Description: desc, Website: s.Website, Discord: s.Discord, Tags: lowerTags,
				})
			}
			if s.Bedrock != nil && s.Bedrock.Host != "" {
				addr := s.Bedrock.Host
				if s.Bedrock.Port > 0 && s.Bedrock.Port != 19132 {
					addr = fmt.Sprintf("%s:%d", s.Bedrock.Host, s.Bedrock.Port)
				}
				out = append(out, Candidate{
					Address: addr, Name: s.Name + " (Bedrock)", Region: "global", Edition: "bedrock",
					Source: "birdflop-api", Description: desc, Website: s.Website, Discord: s.Discord, Tags: append(lowerTags, "bedrock"),
				})
			}
		}
		if len(payload.Servers) < 100 {
			break
		}
		sleepPolite(ctx, 220*time.Millisecond)
	}
	return out
}

func fetchFindMCServerAPI(ctx context.Context) []Candidate {
	var out []Candidate
	for page := 1; page <= 5; page++ {
		if ctx.Err() != nil {
			break
		}
		url := fmt.Sprintf("https://findmcserver.com/api/servers?pageNumber=%d&pageSize=100", page)
		body, status, err := fetchPublicPage(ctx, url)
		if err != nil || status != http.StatusOK {
			break
		}
		var payload struct {
			Data []struct {
				Name             string `json:"name"`
				ShortDescription string `json:"shortDescription"`
				JavaAddress      string `json:"javaAddress"`
				JavaPort         int    `json:"javaPort"`
				BedrockAddress   string `json:"bedrockAddress"`
				BedrockPort      int    `json:"bedrockPort"`
				ServerTags       []struct {
					Name string `json:"name"`
				} `json:"serverTags"`
			} `json:"data"`
		}
		if json.Unmarshal([]byte(body), &payload) != nil || len(payload.Data) == 0 {
			break
		}
		for _, s := range payload.Data {
			var tags []string
			for _, t := range s.ServerTags {
				tags = append(tags, strings.ToLower(t.Name))
			}
			desc := strings.TrimSpace(s.ShortDescription)
			if len(desc) > 280 {
				desc = desc[:280]
			}
			if s.JavaAddress != "" {
				addr := s.JavaAddress
				if s.JavaPort > 0 && s.JavaPort != 25565 {
					addr = fmt.Sprintf("%s:%d", s.JavaAddress, s.JavaPort)
				}
				out = append(out, Candidate{
					Address: addr, Name: s.Name, Region: "global", Edition: "java",
					Source: "findmcserver", Description: desc, Tags: tags,
				})
			}
			if s.BedrockAddress != "" {
				addr := s.BedrockAddress
				if s.BedrockPort > 0 && s.BedrockPort != 19132 {
					addr = fmt.Sprintf("%s:%d", s.BedrockAddress, s.BedrockPort)
				}
				out = append(out, Candidate{
					Address: addr, Name: s.Name + " (Bedrock)", Region: "global", Edition: "bedrock",
					Source: "findmcserver", Description: desc, Tags: append(tags, "bedrock"),
				})
			}
		}
		if len(payload.Data) < 100 {
			break
		}
		sleepPolite(ctx, 220*time.Millisecond)
	}
	return out
}

func fetchPublicPage(ctx context.Context, url string) (string, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", 0, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; MineIndex/2.0)")
	req.Header.Set("Accept", "text/html,application/json,text/plain;q=0.9,*/*;q=0.8")
	resp, err := openHTTPClient.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", resp.StatusCode, nil
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
	if err != nil {
		return "", resp.StatusCode, err
	}
	return string(data), resp.StatusCode, nil
}

func extractHosts(html string, re *regexp.Regexp) []string {
	matches := re.FindAllStringSubmatch(html, -1)
	out := make([]string, 0, len(matches))
	seen := make(map[string]bool)
	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		h := strings.TrimSpace(strings.ToLower(m[1]))
		if h == "" || strings.Contains(h, "лаунчер") || strings.Contains(h, " ") || !strings.Contains(h, ".") {
			continue
		}
		if _, _, _, ok := mcping.ParseAddress(h); !ok {
			continue
		}
		if !seen[h] {
			seen[h] = true
			out = append(out, h)
		}
	}
	return out
}

func sleepPolite(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

func parseSeedText(body, source, region string) []Candidate {
	var out []Candidate
	sc := bufio.NewScanner(strings.NewReader(body))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		host := line
		name := ""
		if hash := strings.IndexByte(line, '#'); hash != -1 {
			host = strings.TrimSpace(line[:hash])
			comment := strings.TrimSpace(line[hash+1:])
			if pipe := strings.IndexByte(comment, '|'); pipe != -1 {
				name = strings.TrimSpace(comment[:pipe])
			} else {
				name = comment
			}
		}
		if fields := strings.Fields(host); len(fields) > 0 {
			host = fields[0]
		}
		if len(name) > 40 || strings.Contains(name, ";") || strings.Contains(strings.ToLower(name), "namemc") || strings.Contains(name, "#") || strings.Contains(strings.ToLower(name), "host") {
			name = ""
		}
		out = append(out, Candidate{
			Address: host,
			Name:    name,
			Region:  region,
			Edition: "java",
			Source:  source,
		})
	}
	return out
}

func detectRegion(host, motd string) string {
	h := strings.ToLower(host)
	if strings.HasSuffix(h, ".ru") || strings.HasSuffix(h, ".su") || strings.HasSuffix(h, ".by") || strings.HasSuffix(h, ".kz") || strings.HasSuffix(h, ".ua") || hasCyrillic(motd) {
		return "ru"
	}
	return "global"
}

func hasCyrillic(s string) bool {
	count := 0
	for _, r := range s {
		if unicode.In(r, unicode.Cyrillic) {
			count++
			if count >= 3 {
				return true
			}
		}
	}
	return false
}
