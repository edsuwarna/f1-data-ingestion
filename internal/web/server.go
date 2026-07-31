package web

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/edsuwarna/f1-data-ingestion/internal/config"
	"github.com/edsuwarna/f1-data-ingestion/internal/db"
	"github.com/edsuwarna/f1-data-ingestion/internal/notifier"
	"github.com/edsuwarna/f1-data-ingestion/internal/scheduler"
	internal_sync "github.com/edsuwarna/f1-data-ingestion/internal/sync"
)

type Server struct {
	cfg    *config.Config
	tsdb   *db.TimescaleStore
	sqlite *db.SQLiteStore
	syncer *internal_sync.Syncer
	sched  *scheduler.Scheduler
	notif  *notifier.Notifier
	mux    *http.ServeMux
	srv    *http.Server

	logStream chan string

	// cache untuk row counts (refresh 30s)
	countsMu    sync.Mutex
	countsCache map[string]int
	countsAt    time.Time
}

func New(cfg *config.Config, tsdb *db.TimescaleStore, sqlite *db.SQLiteStore, syncer *internal_sync.Syncer, sched *scheduler.Scheduler) *Server {
	s := &Server{
		cfg: cfg, tsdb: tsdb, sqlite: sqlite,
		syncer: syncer, sched: sched,
		notif:     notifier.New(sqlite),
		mux:       http.NewServeMux(),
		logStream: make(chan string, 100),
	}
	s.routes()
	return s
}

// cachedRowCounts: query row counts, cache 30 detik biar ga lambat
func (s *Server) cachedRowCounts(ctx context.Context) map[string]int {
	s.countsMu.Lock()
	defer s.countsMu.Unlock()

	if s.countsCache != nil && time.Since(s.countsAt) < 30*time.Second {
		return s.countsCache
	}

	counts, err := s.tsdb.RowCounts(ctx)
	if err != nil {
		// fallback ke cache lama
		if s.countsCache != nil {
			return s.countsCache
		}
		return map[string]int{}
	}
	s.countsCache = counts
	s.countsAt = time.Now()
	return counts
}

func (s *Server) routes() {
	mux := http.NewServeMux()

	// Public (no auth)
	mux.HandleFunc("/login", s.handleLoginPage)
	mux.HandleFunc("/login/submit", s.handleLoginSubmit)
	mux.HandleFunc("/logout", s.handleLogout)
	mux.HandleFunc("/logs/stream", s.requireAuth(s.handleSSE))

	// Auth-protected pages
	mux.HandleFunc("/", s.requireAuth(s.handleDashboard))
	mux.HandleFunc("/status", s.requireAuth(s.handleStatus))
	mux.HandleFunc("/tables", s.requireAuth(s.handleTables))
	mux.HandleFunc("/history", s.requireAuth(s.handleHistory))
	mux.HandleFunc("/meetings", s.requireAuth(s.handleMeetings))
	mux.HandleFunc("/logs", s.requireAuth(s.handleLogs))
	mux.HandleFunc("/notifications", s.requireAuth(s.handleNotifications))
	mux.HandleFunc("/settings", s.requireAuth(s.handleSettings))
	mux.HandleFunc("/sync", s.requireAuth(s.handleSync))
	mux.HandleFunc("/resync/", s.requireAuth(s.handleResync))

	// Settings API
	mux.HandleFunc("/settings/notify", s.requireAuth(s.handleNotifySave))
	mux.HandleFunc("/settings/notify/test", s.requireAuth(s.handleNotifyTest))
	mux.HandleFunc("/settings/db", s.requireAuth(s.handleDBSave))

	// Static files
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("/static"))))

	s.mux = mux
}

func (s *Server) Start(ctx context.Context) error {
	s.srv = &http.Server{
		Addr:    ":" + s.cfg.Port,
		Handler: s.mux,
	}

	go func() {
		log.Printf("[WEB] Listening on :%s", s.cfg.Port)
		if err := s.srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("[WEB] Server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("[WEB] Shutting down...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return s.srv.Shutdown(shutdownCtx)
}

// ─── Auth ───

const sessionCookie = "f1_session"

func (s *Server) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(sessionCookie)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		_, ok := s.sqlite.GetSession(cookie.Value)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next(w, r)
	}
}

func (s *Server) handleLoginPage(w http.ResponseWriter, r *http.Request) {
	// Already logged in? Go to dashboard
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		if _, ok := s.sqlite.GetSession(cookie.Value); ok {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
	}

	html := loginPage
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, html)
}

func (s *Server) handleLoginSubmit(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	r.ParseForm()
	username := r.FormValue("username")
	password := r.FormValue("password")

	userMatch := subtle.ConstantTimeCompare([]byte(username), []byte(s.cfg.DashboardUser)) == 1
	passMatch := false
	if s.cfg.DashboardPass == "" {
		// No password configured — reject all logins for safety
		passMatch = false
	} else {
		passMatch = subtle.ConstantTimeCompare([]byte(password), []byte(s.cfg.DashboardPass)) == 1
	}

	if !userMatch || !passMatch {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	// Create session
	token := generateToken()
	expiresAt := time.Now().Add(24 * time.Hour)
	if err := s.sqlite.CreateSession(token, username, expiresAt); err != nil {
		http.Error(w, "Session error", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  expiresAt,
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		s.sqlite.DeleteSession(cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func generateToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// ─── Dashboard ───

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	rowCounts := s.cachedRowCounts(r.Context())
	lastSync, _ := s.tsdb.LatestSessionEnd(r.Context())
	syncCount := s.sqlite.SyncCount()

	// Real stats from DB (not hardcoded)
	meetingCount := rowCounts["meetings"]
	sessionCount := rowCounts["sessions"]

	totalRows := 0
	for _, c := range rowCounts {
		totalRows += c
	}

	html := s.renderPage(dashboardPage, map[string]interface{}{
		"Year":      s.cfg.SyncYear,
		"Meetings":  meetingCount,
		"Sessions":  sessionCount,
		"TotalRows": totalRows,
		"SyncCount": syncCount,
		"LastSync":  lastSync,
	})
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, html)
}

// ─── Status API ───

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	rowCounts := s.cachedRowCounts(r.Context())
	lastSync, _ := s.tsdb.LatestSessionEnd(r.Context())

	resp := map[string]interface{}{
		"status":    "idle",
		"last_sync": lastSync,
		"tables":    rowCounts,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// ─── SSE Log Stream ───

func (s *Server) handleSSE(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case msg := <-s.logStream:
			fmt.Fprintf(w, "data: %s\n\n", msg)
			flusher.Flush()
		}
	}
}

// ─── Tables Partial ───

func (s *Server) handleTables(w http.ResponseWriter, r *http.Request) {
	rowCounts := s.cachedRowCounts(r.Context())
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	for name, count := range rowCounts {
		fmt.Fprintf(w, "<div class=\"rw\"><span class=\"n\">%s</span><span class=\"c\">%d</span></div>", name, count)
	}
}

// ─── History Partial ───

func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	syncs, _ := s.sqlite.RecentSyncs(10)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	for _, sh := range syncs {
		status := sh["status"]
		if status == "done" { status = "done" } else if status == "error" { status = "error" } else { status = "running" }
		fmt.Fprintf(w, "<div class=\"sh\"><span class=\"sh-d %s\"></span><span class=\"sh-m\">%s / %s</span><span class=\"sh-r\">%s rows</span><span class=\"sh-t\">%sms</span></div>",
			status, sh["meeting_key"], sh["session_key"], sh["rows"], sh["duration_ms"])
	}
}

// ─── Meetings Page ───

func (s *Server) handleMeetings(w http.ResponseWriter, r *http.Request) {
	// Fetch meetings from TimescaleDB
	rows, err := s.tsdb.Pool().Query(r.Context(), `
		SELECT m.meeting_key, m.meeting_name, m.location, m.date_start, m.date_end,
		       (SELECT COUNT(*) FROM sessions s WHERE s.meeting_key = m.meeting_key) as session_count
		FROM meetings m
		ORDER BY m.date_start DESC
		LIMIT 30`)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	type meeting struct {
		Key          int
		Name         string
		Location     string
		DateStart    string
		DateEnd      string
		SessionCount int
	}
	var meetings []meeting
	for rows.Next() {
		var m meeting
		var ds, de string
		if err := rows.Scan(&m.Key, &m.Name, &m.Location, &ds, &de, &m.SessionCount); err != nil {
			continue
		}
		m.DateStart = ds[:10]
		m.DateEnd = de[:10]
		meetings = append(meetings, m)
	}

	html := s.renderPage(meetingsPage, map[string]interface{}{
		"Meetings": meetings,
	})
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, html)
}

// ─── Logs Page ───

func (s *Server) handleLogs(w http.ResponseWriter, r *http.Request) {
	html := s.renderPage(logsPage, map[string]interface{}{})
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, html)
}

// ─── Notifications Page ───

func (s *Server) handleNotifications(w http.ResponseWriter, r *http.Request) {
	settings, _ := s.sqlite.GetAllSettings()
	vals := map[string]interface{}{
		"discord_webhook":  settings["notify_discord_webhook"],
		"slack_webhook":    settings["notify_slack_webhook"],
		"telegram_token":   settings["notify_telegram_token"],
		"telegram_chat_id": settings["notify_telegram_chat_id"],
		"discord_status":   "not-set",
		"slack_status":     "not-set",
		"telegram_status":  "not-set",
	}
	if settings["notify_discord_webhook"] != "" {
		vals["discord_status"] = "connected"
	}
	if settings["notify_slack_webhook"] != "" {
		vals["slack_status"] = "connected"
	}
	if settings["notify_telegram_token"] != "" && settings["notify_telegram_chat_id"] != "" {
		vals["telegram_status"] = "connected"
	}

	html := s.renderPage(notificationsPage, vals)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, html)
}

// ─── Settings Page ───

func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	settings, _ := s.sqlite.GetAllSettings()

	// DB config: prefer SQLite settings, fallback ke env (biar ga keliatan kosong)
	dbHost := settings["db_host"]
	if dbHost == "" {
		dbHost = s.cfg.DBHost
	}
	dbPort := settings["db_port"]
	if dbPort == "" {
		dbPort = s.cfg.DBPort
	}
	dbUser := settings["db_user"]
	if dbUser == "" {
		dbUser = s.cfg.DBUser
	}
	dbName := settings["db_name"]
	if dbName == "" {
		dbName = s.cfg.DBName
	}

	vals := map[string]interface{}{
		"db_host":     dbHost,
		"db_port":     dbPort,
		"db_user":     dbUser,
		"db_password": "",
		"db_name":     dbName,
		"discord_webhook":  settings["notify_discord_webhook"],
		"slack_webhook":    settings["notify_slack_webhook"],
		"telegram_token":   settings["notify_telegram_token"],
		"telegram_chat_id": settings["notify_telegram_chat_id"],
		"discord_status":   "not-set",
		"slack_status":     "not-set",
		"telegram_status":  "not-set",
	}
	if settings["notify_discord_webhook"] != "" {
		vals["discord_status"] = "connected"
	}
	if settings["notify_slack_webhook"] != "" {
		vals["slack_status"] = "connected"
	}
	if settings["notify_telegram_token"] != "" && settings["notify_telegram_chat_id"] != "" {
		vals["telegram_status"] = "connected"
	}

	html := s.renderPage(settingsPage, vals)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, html)
}

// ─── Sync Action ───

func (s *Server) handleSync(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", 405)
		return
	}

	go func() {
		if err := s.syncer.SyncMeetings(context.Background(), s.cfg.SyncYear); err != nil {
			log.Printf("[SYNC] %v", err)
		}
	}()

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// ─── Resync ───

func (s *Server) handleResync(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", 405)
		return
	}

	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		http.Error(w, "Missing meeting key", 400)
		return
	}

	key, err := strconv.Atoi(parts[2])
	if err != nil {
		http.Error(w, "Invalid meeting key", 400)
		return
	}

	go func() {
		if err := s.syncer.ResyncMeeting(context.Background(), key, s.cfg.SyncYear); err != nil {
			log.Printf("[RESYNC] %v", err)
		}
	}()

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// ─── Notify Settings Save ───

func (s *Server) handleNotifySave(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", 405)
		return
	}

	r.ParseForm()
	discord := r.FormValue("discord_webhook")
	slack := r.FormValue("slack_webhook")
	tgToken := r.FormValue("telegram_token")
	tgChat := r.FormValue("telegram_chat_id")

	if discord != "" {
		s.sqlite.SetSetting("notify_discord_webhook", discord)
	}
	if slack != "" {
		s.sqlite.SetSetting("notify_slack_webhook", slack)
	}
	if tgToken != "" {
		s.sqlite.SetSetting("notify_telegram_token", tgToken)
	}
	if tgChat != "" {
		s.sqlite.SetSetting("notify_telegram_chat_id", tgChat)
	}

	http.Redirect(w, r, "/settings", http.StatusSeeOther)
}

// ─── Notify Test ───

func (s *Server) handleNotifyTest(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", 405)
		return
	}

	r.ParseForm()
	channel := r.FormValue("channel")

	var err error
	switch channel {
	case "discord":
		err = s.notif.TestDiscord()
	case "slack":
		err = s.notif.TestSlack()
	case "telegram":
		err = s.notif.TestTelegram()
	default:
		http.Error(w, "Unknown channel", 400)
		return
	}

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.Write([]byte("Test message sent"))
}

// ─── DB Save ───

func (s *Server) handleDBSave(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", 405)
		return
	}

	r.ParseForm()
	if v := r.FormValue("db_host"); v != "" {
		s.sqlite.SetSetting("db_host", v)
	}
	if v := r.FormValue("db_port"); v != "" {
		s.sqlite.SetSetting("db_port", v)
	}
	if v := r.FormValue("db_user"); v != "" {
		s.sqlite.SetSetting("db_user", v)
	}
	if v := r.FormValue("db_password"); v != "" {
		s.sqlite.SetSetting("db_password", v)
	}
	if v := r.FormValue("db_name"); v != "" {
		s.sqlite.SetSetting("db_name", v)
	}

	http.Redirect(w, r, "/settings", http.StatusSeeOther)
}

// ─── Helpers ───

func (s *Server) renderPage(tpl string, data map[string]interface{}) string {
	tmpl, err := template.New("page").Parse(tpl)
	if err != nil {
		return "template error: " + err.Error()
	}
	var buf strings.Builder
	tmpl.Execute(&buf, data)
	return buf.String()
}

func renderHTML(w http.ResponseWriter, tmplStr string, data interface{}) {
	tmpl, err := template.New("page").Funcs(template.FuncMap{
		"add": func(a, b int) int { return a + b },
		"seq": func(n int) []int { r := make([]int, n); for i := range r { r[i] = i }; return r },
	}).Parse(tmplStr)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	tmpl.Execute(w, data)
}

func (s *Server) Log(msg string) {
	select {
	case s.logStream <- msg:
	default:
	}
}
