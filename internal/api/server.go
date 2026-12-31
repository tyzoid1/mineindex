package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html"
	"io/fs"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"mcmon/internal/indexer"
	"mcmon/internal/mcping"
	"mcmon/internal/store"
)

type Server struct {
	store      *store.Store
	indexer    *indexer.Indexer
	staticDir  string
	embedFS    *embed.FS
	mux        *http.ServeMux
	baseURL    string
	adminToken string
	voteSalt   string
	limiter    *rateLimiter
}

type rateLimiter struct {
	mu      sync.Mutex
	buckets map[string][]int64
}

func newRateLimiter() *rateLimiter {
	return &rateLimiter{buckets: make(map[string][]int64)}
}

func (rl *rateLimiter) allow(key string, limit int, windowSec int64) bool {
	now := time.Now().Unix()
	cutoff := now - windowSec

	rl.mu.Lock()
	defer rl.mu.Unlock()

	// Occasional cleanup so memory stays bounded on busy servers.
	if len(rl.buckets) > 4096 {
		for k, ts := range rl.buckets {
			if len(ts) == 0 || ts[len(ts)-1] <= cutoff {
				delete(rl.buckets, k)
			}
		}
	}

	hist := rl.buckets[key]
	kept := hist[:0]
	for _, t := range hist {
		if t > cutoff {
			kept = append(kept, t)
		}
	}
	if len(kept) >= limit {
		rl.buckets[key] = kept
		return false
	}
	kept = append(kept, now)
	rl.buckets[key] = kept
	return true
}

func New(st *store.Store, idx *indexer.Indexer, staticDir, baseURL, adminToken string) *Server {
	salt := os.Getenv("MCMON_VOTE_SALT")
	if salt == "" {
		buf := make([]byte, 16)
		_, _ = rand.Read(buf)
		salt = hex.EncodeToString(buf)
	}
	s := &Server{
		store:      st,
		indexer:    idx,
		staticDir:  staticDir,
		baseURL:    strings.TrimSuffix(baseURL, "/"),
		adminToken: strings.TrimSpace(adminToken),
		voteSalt:   salt,
		limiter:    newRateLimiter(),
		mux:        http.NewServeMux(),
	}
	if s.baseURL == "" {
		s.baseURL = "http://localhost:8080"
	}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler {
	return s.withHeaders(s.mux)
}

func (s *Server) withHeaders(next http.Handler) http.Handler {
	csp := strings.Join([]string{
		"default-src 'self'",
		"script-src 'self' 'unsafe-inline'",
		"style-src 'self' 'unsafe-inline' https://fonts.googleapis.com",
		"font-src 'self' https://fonts.gstatic.com",
		"img-src 'self' data:",
		"connect-src 'self'",
		"frame-ancestors 'none'",
		"base-uri 'none'",
		"object-src 'none'",
	}, "; ")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			h.Set("Content-Security-Policy", csp)
		}
		if strings.HasPrefix(r.URL.Path, "/static/") {
			h.Set("Cache-Control", "public, max-age=86400")
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) routes() {
	// Healthcheck for Docker / reverse proxy / uptime monitoring
	s.mux.HandleFunc("GET /healthz", s.handleHealth)

	// Public API endpoints
	s.mux.HandleFunc("GET /api/stats", s.handleStats)
	s.mux.HandleFunc("GET /api/tags", s.handleTags)
	s.mux.HandleFunc("GET /api/servers", s.handleListServers)
	s.mux.HandleFunc("GET /api/servers/{slug}", s.handleGetServer)
	s.mux.HandleFunc("POST /api/servers/ping", s.handlePingAddress)
	s.mux.HandleFunc("POST /api/servers", s.handleAddServer)
	s.mux.HandleFunc("POST /api/servers/{slug}/refresh", s.handleRefreshServer)
	s.mux.HandleFunc("POST /api/servers/{slug}/vote", s.handleVoteServer)
	s.mux.HandleFunc("POST /api/boost-requests", s.handleCreateBoostRequest)
	s.mux.HandleFunc("POST /api/indexer/bulk", s.handleBulkImport)

	// Admin-token protected maintenance endpoints
	s.mux.HandleFunc("POST /api/indexer/run", s.requireAdmin(s.handleIndexerRun))
	s.mux.HandleFunc("POST /api/indexer/discover", s.requireAdmin(s.handleDiscover))
	s.mux.HandleFunc("GET /api/boost-requests", s.requireAdmin(s.handleListBoostRequests))
	s.mux.HandleFunc("POST /api/admin/boost", s.requireAdmin(s.handleSetBoost))

	// SEO endpoints
	s.mux.HandleFunc("GET /sitemap.xml", s.handleSitemap)
	s.mux.HandleFunc("GET /robots.txt", s.handleRobots)

	// Static assets
	fileFS := http.Dir(s.staticDir + "/static")
	s.mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(fileFS)))

	// SPA + SSR SEO meta fallback
	s.mux.HandleFunc("GET /", s.handlePage)
}

func (s *Server) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.adminToken == "" {
			writeJSONError(w, http.StatusForbidden, "Функция отключена: задайте MCMON_ADMIN_TOKEN")
			return
		}
		tok := strings.TrimSpace(r.Header.Get("X-Admin-Token"))
		if tok == "" {
			if auth := r.Header.Get("Authorization"); strings.HasPrefix(auth, "Bearer ") {
				tok = strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
			}
		}
		if subtle.ConstantTimeCompare([]byte(tok), []byte(s.adminToken)) != 1 {
			writeJSONError(w, http.StatusUnauthorized, "Требуется корректный токен администратора")
			return
		}
		next(w, r)
	}
}

func (s *Server) clientIP(r *http.Request) string {
	if ip := strings.TrimSpace(r.Header.Get("X-Real-IP")); ip != "" {
		return ip
	}
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		if len(parts) > 0 && strings.TrimSpace(parts[0]) != "" {
			return strings.TrimSpace(parts[0])
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	return r.RemoteAddr
}

func (s *Server) checkRate(w http.ResponseWriter, r *http.Request, bucket string, limit int, windowSec int64) bool {
	key := bucket + ":" + s.clientIP(r)
	if !s.limiter.allow(key, limit, windowSec) {
		writeJSONError(w, http.StatusTooManyRequests, "Слишком много запросов — попробуйте через минуту")
		return false
	}
	return true
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	st, err := s.store.GetStats()
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":           true,
		"totalServers": st.TotalServers,
		"lastCheck":    st.LastCheckedAt,
	})
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	st, err := s.store.GetStats()
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"stats":   st,
		"indexer": s.indexer.Status(),
	})
}

func (s *Server) handleTags(w http.ResponseWriter, r *http.Request) {
	tags, err := s.store.ListTags()
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tags": tags})
}

func (s *Server) handleListServers(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	pageSize, _ := strconv.Atoi(q.Get("pageSize"))
	minP, _ := strconv.Atoi(q.Get("minPlayers"))
	maxP, _ := strconv.Atoi(q.Get("maxPlayers"))
	onlyOnline := q.Get("online") == "1" || q.Get("online") == "true"

	res, err := s.store.ListServers(store.ListParams{
		Query:      q.Get("q"),
		Tag:        q.Get("tag"),
		Edition:    q.Get("edition"),
		Region:     q.Get("region"),
		MinPlayers: minP,
		MaxPlayers: maxP,
		OnlyOnline: onlyOnline,
		Sort:       q.Get("sort"),
		Page:       page,
		PageSize:   pageSize,
	})
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleGetServer(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	srv, err := s.store.GetServerBySlug(slug, true)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "Сервер не найден")
		return
	}

	// Auto-reping on demand if last check is older than 60s
	refreshed := false
	if r.URL.Query().Get("live") != "0" && time.Since(srv.LastCheckedAt) > 60*time.Second {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		res := mcping.Ping(ctx, srv.PrimaryAddress, srv.Edition, 2800*time.Millisecond)
		cancel()
		tags := indexer.ClassifyTags(res, srv.Name, srv.Description, nil)
		if outcome, uerr := s.store.UpsertFromPing(res, srv.Name, srv.Region, srv.Source, srv.Description, srv.Website, tags); uerr == nil {
			srv, _ = s.store.GetServerByID(outcome.Server.ID, true)
			refreshed = true
		}
	}

	rangeKey := r.URL.Query().Get("range")
	if rangeKey == "" {
		rangeKey = "24h"
	}
	history, _ := s.store.GetHistory(srv.ID, rangeKey)

	writeJSON(w, http.StatusOK, map[string]any{
		"server":    srv,
		"history":   history,
		"range":     rangeKey,
		"refreshed": refreshed,
	})
}

func (s *Server) handleRefreshServer(w http.ResponseWriter, r *http.Request) {
	if !s.checkRate(w, r, "refresh", 10, 60) {
		return
	}
	slug := r.PathValue("slug")
	srv, err := s.store.GetServerBySlug(slug, true)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "Сервер не найден")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	res := mcping.Ping(ctx, srv.PrimaryAddress, srv.Edition, 4*time.Second)
	tags := indexer.ClassifyTags(res, srv.Name, srv.Description, nil)
	outcome, err := s.store.UpsertFromPing(res, srv.Name, srv.Region, srv.Source, srv.Description, srv.Website, tags)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	updated, _ := s.store.GetServerByID(outcome.Server.ID, true)
	history, _ := s.store.GetHistory(updated.ID, "24h")
	writeJSON(w, http.StatusOK, map[string]any{
		"server":  updated,
		"history": history,
		"ping":    res,
	})
}

func (s *Server) handleVoteServer(w http.ResponseWriter, r *http.Request) {
	if !s.checkRate(w, r, "vote", 15, 60) {
		return
	}
	slug := r.PathValue("slug")
	var body struct {
		Nickname string `json:"nickname"`
	}
	_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&body)

	sum := sha256.Sum256([]byte(s.voteSalt + "|" + s.clientIP(r)))
	voterHash := hex.EncodeToString(sum[:16])

	res, err := s.store.VoteServer(slug, voterHash, body.Nickname)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "Сервер не найден")
		return
	}
	if res.AlreadyVoted {
		writeJSON(w, http.StatusTooManyRequests, map[string]any{
			"error":      "Вы уже голосовали за этот сервер. Повторить можно через 12 часов.",
			"votesTotal": res.VotesTotal,
			"votesMonth": res.VotesMonth,
			"nextVoteAt": res.NextVoteAt,
		})
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleCreateBoostRequest(w http.ResponseWriter, r *http.Request) {
	if !s.checkRate(w, r, "boost_req", 5, 60) {
		return
	}
	var body struct {
		ServerAddress string `json:"serverAddress"`
		Plan          string `json:"plan"`
		Contact       string `json:"contact"`
		Comment       string `json:"comment"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Некорректный формат заявки")
		return
	}
	if _, _, _, ok := mcping.ParseAddress(strings.TrimSpace(body.ServerAddress)); !ok {
		writeJSONError(w, http.StatusBadRequest, "Укажите корректный адрес сервера (например: play.myserver.ru)")
		return
	}
	if strings.TrimSpace(body.Contact) == "" {
		writeJSONError(w, http.StatusBadRequest, "Оставьте контакт (Telegram или email) для связи")
		return
	}
	plan := strings.TrimSpace(body.Plan)
	switch plan {
	case "start", "highlight", "top":
	default:
		plan = "highlight"
	}
	req, err := s.store.CreateBoostRequest(body.ServerAddress, plan, body.Contact, body.Comment)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Не удалось сохранить заявку")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"request": req,
		"message": "Заявка принята! Мы свяжемся с вами для подключения продвижения.",
	})
}

func (s *Server) handleListBoostRequests(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.ListBoostRequests(50)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleSetBoost(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Slug  string `json:"slug"`
		Score int    `json:"score"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil || body.Slug == "" {
		writeJSONError(w, http.StatusBadRequest, "Укажите slug и score")
		return
	}
	if err := s.store.SetBoostScore(body.Slug, body.Score); err != nil {
		writeJSONError(w, http.StatusNotFound, "Сервер не найден")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "slug": body.Slug, "score": body.Score})
}

func (s *Server) handlePingAddress(w http.ResponseWriter, r *http.Request) {
	if !s.checkRate(w, r, "ping", 20, 60) {
		return
	}
	var body struct {
		Address string `json:"address"`
		Edition string `json:"edition"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Некорректный JSON")
		return
	}
	addr := strings.TrimSpace(body.Address)
	if addr == "" {
		writeJSONError(w, http.StatusBadRequest, "Укажите IP или домен сервера")
		return
	}
	if _, _, _, ok := mcping.ParseAddress(addr); !ok {
		writeJSONError(w, http.StatusBadRequest, "Неверный формат адреса (пример: play.funtime.su или mc.example.com:25565)")
		return
	}
	ed := body.Edition
	if ed == "" {
		ed = "auto"
	}

	ctx, cancel := context.WithTimeout(r.Context(), 6*time.Second)
	defer cancel()
	res := mcping.Ping(ctx, addr, ed, 4500*time.Millisecond)
	tags := indexer.ClassifyTags(res, "", "", nil)

	writeJSON(w, http.StatusOK, map[string]any{
		"result":        res,
		"suggestedTags": tags,
	})
}

func (s *Server) handleAddServer(w http.ResponseWriter, r *http.Request) {
	if !s.checkRate(w, r, "add", 10, 60) {
		return
	}
	var body struct {
		Address     string   `json:"address"`
		Name        string   `json:"name"`
		Edition     string   `json:"edition"`
		Region      string   `json:"region"`
		Description string   `json:"description"`
		Website     string   `json:"website"`
		Tags        []string `json:"tags"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384)).Decode(&body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Некорректный JSON")
		return
	}
	addr := strings.TrimSpace(body.Address)
	if _, _, _, ok := mcping.ParseAddress(addr); !ok {
		writeJSONError(w, http.StatusBadRequest, "Неверный адрес сервера")
		return
	}
	ed := body.Edition
	if ed == "" {
		ed = "auto"
	}
	region := body.Region
	if region != "global" {
		region = "ru"
	}

	ctx, cancel := context.WithTimeout(r.Context(), 6*time.Second)
	defer cancel()
	res := mcping.Ping(ctx, addr, ed, 4500*time.Millisecond)
	if !res.Online {
		writeJSONError(w, http.StatusUnprocessableEntity, "Сервер не ответил. Проверьте IP, порт и что сервер включён.")
		return
	}

	tags := indexer.ClassifyTags(res, body.Name, body.Description, body.Tags)
	outcome, err := s.store.UpsertFromPing(res, body.Name, region, "user-submit", body.Description, body.Website, tags)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	full, _ := s.store.GetServerByID(outcome.Server.ID, true)
	outcome.Server = full
	writeJSON(w, http.StatusOK, outcome)
}

func (s *Server) handleIndexerRun(w http.ResponseWriter, r *http.Request) {
	mode := r.URL.Query().Get("mode")
	if s.indexer.Status().Running {
		writeJSON(w, http.StatusConflict, map[string]any{
			"message": "Обновление уже выполняется",
			"indexer": s.indexer.Status(),
		})
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		if mode == "seed" {
			s.indexer.SeedAndIndex(ctx)
		} else {
			s.indexer.PollDue(ctx, 200)
		}
	}()
	writeJSON(w, http.StatusAccepted, map[string]any{
		"message": "Запустили обновление индекса",
		"indexer": s.indexer.Status(),
	})
}

func (s *Server) handleDiscover(w http.ResponseWriter, r *http.Request) {
	if s.indexer.Status().Running {
		writeJSON(w, http.StatusConflict, map[string]any{
			"message": "Сбор серверов уже идёт",
			"indexer": s.indexer.Status(),
		})
		return
	}
	pages, _ := strconv.Atoi(r.URL.Query().Get("pages"))
	if pages <= 0 || pages > 60 {
		pages = 40
	}
	includeGlobal := r.URL.Query().Get("global") != "0"
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
		defer cancel()
		s.indexer.DiscoverFromOpenSources(ctx, pages, includeGlobal)
	}()
	writeJSON(w, http.StatusAccepted, map[string]any{
		"message": "Запустили сбор серверов из открытых источников",
		"pages":   pages,
		"global":  includeGlobal,
	})
}

func (s *Server) handleBulkImport(w http.ResponseWriter, r *http.Request) {
	if !s.checkRate(w, r, "bulk", 3, 60) {
		return
	}
	var body struct {
		List    string `json:"list"`
		Region  string `json:"region"`
		Edition string `json:"edition"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64*1024)).Decode(&body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Некорректный JSON")
		return
	}
	rawLines := strings.FieldsFunc(body.List, func(r rune) bool {
		return r == '\n' || r == '\r' || r == ',' || r == ';'
	})
	if len(rawLines) == 0 {
		writeJSONError(w, http.StatusBadRequest, "Вставьте хотя бы один IP или домен")
		return
	}
	if len(rawLines) > 50 {
		rawLines = rawLines[:50]
	}
	region := body.Region
	if region != "global" {
		region = "ru"
	}
	ed := body.Edition
	if ed == "" {
		ed = "auto"
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	res := s.indexer.BulkImport(ctx, rawLines, region, ed)
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleRobots(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "User-agent: *\nAllow: /\nDisallow: /api/\nSitemap: %s/sitemap.xml\n", s.baseURL)
}

func (s *Server) handleSitemap(w http.ResponseWriter, r *http.Request) {
	type urlEntry struct {
		Loc        string `xml:"loc"`
		LastMod    string `xml:"lastmod,omitempty"`
		ChangeFreq string `xml:"changefreq,omitempty"`
		Priority   string `xml:"priority,omitempty"`
	}
	type urlSet struct {
		XMLName xml.Name   `xml:"urlset"`
		Xmlns   string     `xml:"xmlns,attr"`
		URLs    []urlEntry `xml:"url"`
	}

	entries := []urlEntry{
		{Loc: s.baseURL + "/", ChangeFreq: "hourly", Priority: "1.0"},
		{Loc: s.baseURL + "/check", ChangeFreq: "weekly", Priority: "0.7"},
		{Loc: s.baseURL + "/add", ChangeFreq: "weekly", Priority: "0.7"},
		{Loc: s.baseURL + "/promote", ChangeFreq: "weekly", Priority: "0.6"},
	}

	if tags, err := s.store.ListTags(); err == nil {
		for _, t := range tags {
			entries = append(entries, urlEntry{
				Loc:        s.baseURL + "/tag/" + t.Slug,
				ChangeFreq: "daily",
				Priority:   "0.8",
			})
		}
	}
	if slugs, err := s.store.GetAllSlugs(); err == nil {
		for _, item := range slugs {
			lm := ""
			if item.TS > 0 {
				lm = time.Unix(item.TS, 0).UTC().Format("2006-01-02")
			}
			entries = append(entries, urlEntry{
				Loc:        s.baseURL + "/server/" + item.Slug,
				LastMod:    lm,
				ChangeFreq: "hourly",
				Priority:   "0.6",
			})
		}
	}

	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	_, _ = w.Write([]byte(xml.Header))
	enc := xml.NewEncoder(w)
	enc.Indent("", "  ")
	_ = enc.Encode(urlSet{
		Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9",
		URLs:  entries,
	})
}

func (s *Server) handlePage(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeJSONError(w, http.StatusNotFound, "Not found")
		return
	}

	indexBytes, err := os.ReadFile(s.staticDir + "/index.html")
	if err != nil && s.embedFS != nil {
		indexBytes, err = fs.ReadFile(s.embedFS, "index.html")
	}
	if err != nil {
		http.Error(w, "Frontend not found", http.StatusInternalServerError)
		return
	}

	st, _ := s.store.GetStats()
	title := fmt.Sprintf("МайнИндекс — рейтинг %d серверов Майнкрафт с живым онлайном", st.TotalServers)
	desc := fmt.Sprintf("Выбирайте лучшие сервера Minecraft Java и Bedrock. Сейчас играют %d человек. Удобный поиск по режимам, графики онлайна, голосование и проверка IP.", st.TotalPlayers)
	canonical := s.baseURL + r.URL.Path

	path := r.URL.Path
	if strings.HasPrefix(path, "/server/") {
		slug := strings.Trim(strings.TrimPrefix(path, "/server/"), "/")
		if srv, err := s.store.GetServerBySlug(slug, true); err == nil {
			title = fmt.Sprintf("%s (%s) — онлайн, график и IP | МайнИндекс", srv.Name, srv.PrimaryAddress)
			desc = fmt.Sprintf("Сервер Майнкрафт %s: сейчас играют %d из %d, пинг %d мс. %s", srv.Name, srv.PlayersOnline, srv.PlayersMax, srv.LatencyMs, srv.MOTD)
		}
	} else if strings.HasPrefix(path, "/tag/") {
		slug := strings.Trim(strings.TrimPrefix(path, "/tag/"), "/")
		if tags, err := s.store.ListTags(); err == nil {
			for _, t := range tags {
				if t.Slug == slug {
					title = fmt.Sprintf("Сервера Майнкрафт «%s» — %d серверов онлайн | МайнИндекс", t.Name, t.Count)
					desc = fmt.Sprintf("Подборка серверов Minecraft в режиме «%s». Живой онлайн, графики, голоса игроков и удобные адреса для входа.", t.Name)
					break
				}
			}
		}
	} else if path == "/check" {
		title = "Проверить сервер Майнкрафт по IP | МайнИндекс"
		desc = "Быстрая проверка любого сервера Minecraft Java и Bedrock: онлайн, версия, описание и пинг."
	} else if path == "/add" {
		title = "Добавить сервер Майнкрафт | МайнИндекс"
		desc = "Бесплатно добавьте свой сервер Minecraft в рейтинг МайнИндекс — с графиками онлайна и голосованием игроков."
	} else if path == "/promote" {
		title = "Продвижение сервера Майнкрафт | МайнИндекс"
		desc = "Выделение и подъём вашего сервера Minecraft в каталоге МайнИндекс без навязчивых баннеров."
	}

	jsonLD, _ := json.Marshal(map[string]any{
		"@context": "https://schema.org",
		"@type":    "WebSite",
		"name":     "МайнИндекс",
		"url":      s.baseURL,
		"potentialAction": map[string]any{
			"@type":       "SearchAction",
			"target":      s.baseURL + "/?q={search_term_string}",
			"query-input": "required name=search_term_string",
		},
	})

	pageHTML := string(indexBytes)
	pageHTML = strings.ReplaceAll(pageHTML, "__SEO_TITLE__", html.EscapeString(title))
	pageHTML = strings.ReplaceAll(pageHTML, "__SEO_DESC__", html.EscapeString(desc))
	pageHTML = strings.ReplaceAll(pageHTML, "__SEO_CANONICAL__", html.EscapeString(canonical))
	pageHTML = strings.Replace(pageHTML, "__SEO_JSONLD__", string(jsonLD), 1)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write([]byte(pageHTML))
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": msg})
}
