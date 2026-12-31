package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"mcmon/internal/api"
	"mcmon/internal/indexer"
	"mcmon/internal/store"
)

func main() {
	addr := flag.String("addr", envOr("MCMON_ADDR", ":8080"), "HTTP listen address")
	dbPath := flag.String("db", envOr("MCMON_DB", "./data/mcmon.db"), "SQLite database path")
	webDir := flag.String("web", envOr("MCMON_WEB", "./web"), "Static web directory")
	baseURL := flag.String("base-url", envOr("MCMON_BASE_URL", "http://localhost:8080"), "Public base URL for SEO/sitemap")
	adminToken := flag.String("admin-token", envOr("MCMON_ADMIN_TOKEN", ""), "Admin bearer/X-Admin-Token secret for maintenance endpoints")
	workers := flag.Int("workers", 48, "Concurrent ping workers")
	discoverPages := flag.Int("discover-pages", 0, "Run multi-source open discovery (number of RU catalog pages, e.g. 28) and exit")
	discoverTopg := flag.Int("discover-topg", 0, "Number of global topg.org pages to harvest (40 hosts/page, max 240)")
	discoverGlobal := flag.Bool("discover-global", true, "Include open global APIs/datasets during discovery")
	discoverQueueOnly := flag.Bool("discover-queue-only", false, "Only fill discovery_queue without bursting pings immediately")
	flag.Parse()

	if err := os.MkdirAll(filepath.Dir(*dbPath), 0o755); err != nil {
		log.Fatalf("mkdir data dir: %v", err)
	}

	st, err := store.Open(*dbPath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer st.Close()

	idx := indexer.New(st, *workers)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// One-shot mass discovery mode
	if *discoverPages > 0 || *discoverTopg > 0 {
		sum := idx.DiscoverExtended(ctx, *discoverPages, *discoverTopg, *discoverGlobal, !*discoverQueueOnly)
		log.Printf("CLI discovery finished: %+v", sum)
		return
	}

	// Seed & index immediately on first launch so the database fills with real live Minecraft servers.
	if stats, err := st.GetStats(); err == nil && stats.TotalServers == 0 {
		go func() {
			log.Printf("empty database detected: indexing %d open-source servers...", len(indexer.OpenSeedList))
			found, online, merged := idx.SeedAndIndex(ctx)
			log.Printf("initial index complete: checked=%d online=%d mirrors_merged=%d", found, online, merged)
		}()
	}

	// Start daily open-source discovery + background tiered polling loop
	go idx.StartLoop(ctx)

	srvAPI := api.New(st, idx, *webDir, *baseURL, *adminToken)
	httpSrv := &http.Server{
		Addr:              *addr,
		Handler:           srvAPI.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      75 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("МайнИндекс listening on %s (db=%s, workers=%d)", *addr, *dbPath, *workers)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http serve: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down gracefully...")
	shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutCtx)
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
