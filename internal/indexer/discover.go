package indexer

import (
	"bufio"
	"context"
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
	Tags        []string
	Priority    bool
}

// DiscoverSummary reports the outcome of a multi-source discovery run.
type DiscoverSummary struct {
	Discovered int `json:"discovered"`
	Checked    int `json:"checked"`
	Online     int `json:"online"`
	Created    int `json:"created"`
	Merged     int `json:"merged"`
	Updated    int `json:"updated"`
	DurationMs int `json:"durationMs"`
}

var (
	openHTTPClient = &http.Client{Timeout: 12 * time.Second}
	// Matches server addresses rendered inside public copy widgets on mineserv.top
	mineservCopyRe = regexp.MustCompile(`class="clipboard-copy[^"]*"[^>]*>\s*<span[^>]*>\s*([a-zA-Z0-9._:-]+)\s*</span>`)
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

// DiscoverFromOpenSources gathers candidates from MIT GitHub datasets and public Russian directory pages
// (respecting errors/blocks strictly), pings them concurrently in Go, and stores online servers with mirror merging.
func (idx *Indexer) DiscoverFromOpenSources(ctx context.Context, ruPages int, includeGlobal bool) DiscoverSummary {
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

	seen := make(map[string]bool)
	var priorityCandidates, bulkCandidates []Candidate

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
			priorityCandidates = append(priorityCandidates, c)
		} else {
			bulkCandidates = append(bulkCandidates, c)
		}
	}

	// 1. Always seed curated list first (with higher timeout and curated RU descriptions/tags)
	for _, s := range OpenSeedList {
		add(Candidate{
			Address: s.Address, Name: s.Name, Region: s.Region, Edition: s.Edition, Source: s.Source,
			Description: s.Description, Website: s.Website, Tags: s.Tags, Priority: true,
		})
	}

	// 2. Public Russian catalog pages (mineserv.top/?p=1..N) — polite 650ms pause between pages
	if ruPages > 0 {
		for p := 1; p <= ruPages; p++ {
			if ctx.Err() != nil {
				break
			}
			url := fmt.Sprintf("https://mineserv.top/?p=%d", p)
			body, status, err := fetchPublicPage(ctx, url)
			if err != nil || status != http.StatusOK {
				log.Printf("discover mineserv page %d stopped: status=%d err=%v", p, status, err)
				break
			}
			found := extractMineservHosts(body)
			if len(found) == 0 {
				break
			}
			for _, h := range found {
				add(Candidate{Address: h, Region: "ru", Edition: "java", Source: "mineserv-top"})
			}
			if p < ruPages {
				select {
				case <-ctx.Done():
					break
				case <-time.After(650 * time.Millisecond):
				}
			}
		}
	}

	// 3. MIT-licensed open server lists from GitHub (global/NameMC/etc.)
	if includeGlobal {
		for _, ds := range OpenDatasetURLs {
			if ctx.Err() != nil {
				break
			}
			body, status, err := fetchPublicPage(ctx, ds.URL)
			if err != nil || status != http.StatusOK {
				log.Printf("discover dataset %s skipped: status=%d err=%v", ds.Name, status, err)
				continue
			}
			for _, c := range parseSeedText(body, ds.Name, ds.Region) {
				add(c)
			}
		}
	}

	totalDiscovered := len(priorityCandidates) + len(bulkCandidates)
	log.Printf("discovery collected %d unique candidate hosts (%d priority); starting concurrent ping sweep...", totalDiscovered, len(priorityCandidates))

	// 4. High-concurrency native Go ping pool (fast, zero external APIs)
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
					ed := c.Edition
					if ed == "" {
						ed = "java"
					}
					res := mcping.Ping(ctx, c.Address, ed, timeout)
					checked.Add(1)
					if !res.Online {
						continue
					}
					online.Add(1)

					region := c.Region
					if region == "" {
						region = detectRegion(res.Host, res.MOTD)
					} else if region == "global" && hasCyrillic(res.MOTD) {
						region = "ru"
					}

					tags := ClassifyTags(res, c.Name, c.Description, c.Tags)
					outcome, err := idx.store.UpsertFromPing(res, c.Name, region, c.Source, c.Description, c.Website, tags)
					if err != nil {
						continue
					}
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

	// Priority pass first so well-known networks keep their canonical slugs and descriptions
	runBatch(priorityCandidates, 16, 4500*time.Millisecond)
	runBatch(bulkCandidates, workers, 2800*time.Millisecond)

	summary := DiscoverSummary{
		Discovered: totalDiscovered,
		Checked:    int(checked.Load()),
		Online:     int(online.Load()),
		Created:    int(created.Load()),
		Merged:     int(merged.Load()),
		Updated:    int(updated.Load()),
		DurationMs: int(time.Since(start).Milliseconds()),
	}

	idx.mu.Lock()
	idx.status.LastRunFound = summary.Checked
	idx.status.LastRunOnline = summary.Online
	idx.status.LastRunMerged = summary.Merged
	idx.mu.Unlock()

	log.Printf("discovery done in %dms: discovered=%d online=%d created=%d merged=%d updated=%d",
		summary.DurationMs, summary.Discovered, summary.Online, summary.Created, summary.Merged, summary.Updated)
	return summary
}

func fetchPublicPage(ctx context.Context, url string) (string, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", 0, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; MineIndex/1.0)")
	req.Header.Set("Accept", "text/html,text/plain;q=0.9,*/*;q=0.8")
	resp, err := openHTTPClient.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", resp.StatusCode, nil
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	if err != nil {
		return "", resp.StatusCode, err
	}
	return string(data), resp.StatusCode, nil
}

func extractMineservHosts(html string) []string {
	matches := mineservCopyRe.FindAllStringSubmatch(html, -1)
	out := make([]string, 0, len(matches))
	seen := make(map[string]bool)
	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		h := strings.TrimSpace(strings.ToLower(m[1]))
		if h == "" || strings.Contains(h, "лаунчер") || strings.Contains(h, " ") {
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
			// Format: "Name | 123 players | source"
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
