package indexer

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"mcmon/internal/mcping"
	"mcmon/internal/store"
)

type Status struct {
	Running       bool      `json:"running"`
	Workers       int       `json:"workers"`
	ActiveTask    string    `json:"activeTask"`
	LastRunAt     time.Time `json:"lastRunAt"`
	LastRunFound  int       `json:"lastRunFound"`
	LastRunMerged int       `json:"lastRunMerged"`
	LastRunOnline int       `json:"lastRunOnline"`
	TotalRuns     int64     `json:"totalRuns"`
}

type Indexer struct {
	store   *store.Store
	workers int
	timeout time.Duration

	mu      sync.Mutex
	running bool
	status  Status
}

func New(st *store.Store, workers int) *Indexer {
	if workers <= 0 {
		workers = 16
	}
	return &Indexer{
		store:   st,
		workers: workers,
		timeout: 3500 * time.Millisecond,
		status: Status{
			Workers: workers,
		},
	}
}

func (idx *Indexer) Status() Status {
	idx.mu.Lock()
	defer idx.mu.Unlock()
	return idx.status
}

func (idx *Indexer) setRunning(active bool, task string) {
	idx.mu.Lock()
	idx.running = active
	idx.status.Running = active
	idx.status.ActiveTask = task
	idx.mu.Unlock()
}

// SeedAndIndex inserts/pings the curated open seed list concurrently.
func (idx *Indexer) SeedAndIndex(ctx context.Context) (indexed, online, merged int) {
	idx.mu.Lock()
	if idx.running {
		idx.mu.Unlock()
		return 0, 0, 0
	}
	idx.running = true
	idx.status.Running = true
	idx.status.ActiveTask = "Индексация открытой базы серверов"
	idx.mu.Unlock()

	defer func() {
		idx.mu.Lock()
		idx.running = false
		idx.status.Running = false
		idx.status.ActiveTask = ""
		idx.status.LastRunAt = time.Now().UTC()
		idx.status.LastRunFound = indexed
		idx.status.LastRunOnline = online
		idx.status.LastRunMerged = merged
		idx.status.TotalRuns++
		idx.mu.Unlock()
	}()

	var idxCnt, onCnt, mrgCnt atomic.Int64
	jobs := make(chan SeedEntry, len(OpenSeedList))
	for _, entry := range OpenSeedList {
		jobs <- entry
	}
	close(jobs)

	var wg sync.WaitGroup
	for i := 0; i < idx.workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for entry := range jobs {
				if ctx.Err() != nil {
					return
				}
				res := mcping.Ping(ctx, entry.Address, entry.Edition, idx.timeout)
				tags := ClassifyTags(res, entry.Name, entry.Description, entry.Tags)
				outcome, err := idx.store.UpsertFromPing(res, entry.Name, entry.Region, entry.Source, entry.Description, entry.Website, tags)
				if err == nil {
					idxCnt.Add(1)
					if res.Online {
						onCnt.Add(1)
					}
					if outcome.MergedMirror {
						mrgCnt.Add(1)
					}
				}
			}
		}()
	}
	wg.Wait()

	return int(idxCnt.Load()), int(onCnt.Load()), int(mrgCnt.Load())
}

// PollDue refreshes servers whose tiered polling interval has elapsed.
func (idx *Indexer) PollDue(ctx context.Context, limit int) (checked, online int) {
	idx.mu.Lock()
	if idx.running {
		idx.mu.Unlock()
		return 0, 0
	}
	idx.running = true
	idx.status.Running = true
	idx.status.ActiveTask = "Фоновое обновление онлайна"
	idx.mu.Unlock()

	defer func() {
		idx.mu.Lock()
		idx.running = false
		idx.status.Running = false
		idx.status.ActiveTask = ""
		idx.status.LastRunAt = time.Now().UTC()
		idx.status.LastRunFound = checked
		idx.status.LastRunOnline = online
		idx.status.TotalRuns++
		idx.mu.Unlock()
	}()

	targets, err := idx.store.GetServersDueForPoll(limit)
	if err != nil || len(targets) == 0 {
		return 0, 0
	}

	var chkCnt, onCnt atomic.Int64
	jobs := make(chan store.PollTarget, len(targets))
	for _, t := range targets {
		jobs <- t
	}
	close(jobs)

	var wg sync.WaitGroup
	n := idx.workers
	if len(targets) < n {
		n = len(targets)
	}
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for t := range jobs {
				if ctx.Err() != nil {
					return
				}
				res := mcping.Ping(ctx, t.Address, t.Edition, idx.timeout)
				tags := ClassifyTags(res, t.Name, "", nil)
				if _, err := idx.store.UpsertFromPing(res, t.Name, t.Region, t.Source, "", "", tags); err == nil {
					chkCnt.Add(1)
					if res.Online {
						onCnt.Add(1)
					}
				}
			}
		}()
	}
	wg.Wait()

	// Periodically keep history compact
	idx.store.PruneOldSamples()
	return int(chkCnt.Load()), int(onCnt.Load())
}

// BulkResult summarizes a batch IP/domain import run.
type BulkResult struct {
	Total    int `json:"total"`
	Online   int `json:"online"`
	Created  int `json:"created"`
	Merged   int `json:"merged"`
	Updated  int `json:"updated"`
	Skipped  int `json:"skipped"`
	Duration int `json:"durationMs"`
}

// BulkImport pings and indexes a user-provided list of addresses (up to 200 at once).
func (idx *Indexer) BulkImport(ctx context.Context, addresses []string, region, edition string) BulkResult {
	start := time.Now()
	clean := make([]string, 0, len(addresses))
	seen := make(map[string]bool)
	for _, raw := range addresses {
		a := strings.TrimSpace(raw)
		if a == "" || strings.HasPrefix(a, "#") {
			continue
		}
		if _, _, _, ok := mcping.ParseAddress(a); !ok {
			continue
		}
		key := strings.ToLower(a)
		if seen[key] {
			continue
		}
		seen[key] = true
		clean = append(clean, a)
		if len(clean) >= 200 {
			break
		}
	}

	var onlineCnt, createdCnt, mergedCnt, updatedCnt, skippedCnt atomic.Int64
	if len(clean) == 0 {
		return BulkResult{Skipped: len(addresses)}
	}

	jobs := make(chan string, len(clean))
	for _, a := range clean {
		jobs <- a
	}
	close(jobs)

	var wg sync.WaitGroup
	workers := 12
	if len(clean) < workers {
		workers = len(clean)
	}
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for addr := range jobs {
				if ctx.Err() != nil {
					return
				}
				res := mcping.Ping(ctx, addr, edition, 3500*time.Millisecond)
				if !res.Online {
					skippedCnt.Add(1)
					continue
				}
				onlineCnt.Add(1)
				tags := ClassifyTags(res, "", "", nil)
				outcome, err := idx.store.UpsertFromPing(res, "", region, "bulk-import", "", "", tags)
				if err != nil {
					skippedCnt.Add(1)
					continue
				}
				if outcome.Created {
					createdCnt.Add(1)
				} else if outcome.MergedMirror {
					mergedCnt.Add(1)
				} else {
					updatedCnt.Add(1)
				}
			}
		}()
	}
	wg.Wait()

	return BulkResult{
		Total:    len(clean),
		Online:   int(onlineCnt.Load()),
		Created:  int(createdCnt.Load()),
		Merged:   int(mergedCnt.Load()),
		Updated:  int(updatedCnt.Load()),
		Skipped:  int(skippedCnt.Load()),
		Duration: int(time.Since(start).Milliseconds()),
	}
}

// StartLoop runs background polling every minute using tiered server intervals,
// plus gently drains discovery_queue so the server catalog keeps growing on modest VPS hardware.
func (idx *Indexer) StartLoop(ctx context.Context) {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()
	var tick int
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			tick++
			idx.PollDue(ctx, 250)
			if !idx.Status().Running {
				if st, err := idx.store.GetStats(); err == nil && st.QueuePending > 0 {
					idx.DrainQueue(ctx, 60)
				} else if tick%720 == 1 {
					// Auto-harvest fresh public candidates into the queue every 12h without heavy burst sweeping.
					go idx.DiscoverExtended(ctx, 28, 60, true, false)
				}
			}
		}
	}
}
