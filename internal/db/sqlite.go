package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

type SQLiteStore struct {
	db *sql.DB
}

func NewSQLite(path string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite", path+"?_journal_mode=WAL&_busy_timeout=5000")
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	s := &SQLiteStore{db: db}
	if err := s.migrate(); err != nil {
		return nil, fmt.Errorf("sqlite migrate: %w", err)
	}
	// Mark any stuck 'running' syncs as interrupted (container restarted mid-sync)
	s.db.Exec("UPDATE sync_history SET status='error', error_msg='interrupted by restart' WHERE status='running'")
	return s, nil
}

func (s *SQLiteStore) Close() {
	s.db.Close()
}

func (s *SQLiteStore) migrate() error {
	sql := `	CREATE TABLE IF NOT EXISTS sync_history (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		meeting_key INTEGER NOT NULL,
		session_key INTEGER,
		started_at TEXT NOT NULL,
		ended_at TEXT,
		status TEXT NOT NULL DEFAULT 'running',
		rows_inserted INTEGER DEFAULT 0,
		duration_ms INTEGER DEFAULT 0,
		error_msg TEXT
	);
	CREATE TABLE IF NOT EXISTS activity_log (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		timestamp TEXT NOT NULL,
		level TEXT NOT NULL,
		message TEXT NOT NULL
	);
	CREATE TABLE IF NOT EXISTS settings (
		key TEXT PRIMARY KEY,
		value TEXT NOT NULL
	);
	CREATE TABLE IF NOT EXISTS sessions (
		token TEXT PRIMARY KEY,
		username TEXT NOT NULL,
		expires_at TEXT NOT NULL,
		created_at TEXT NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_sync_meeting ON sync_history(meeting_key);
	CREATE INDEX IF NOT EXISTS idx_log_ts ON activity_log(timestamp);
	`
	_, err := s.db.Exec(sql)
	return err
}

// ---- Sessions (login) ----

func (s *SQLiteStore) CreateSession(token, username string, expiresAt time.Time) error {
	_, err := s.db.Exec("INSERT INTO sessions (token, username, expires_at, created_at) VALUES (?, ?, ?, ?)",
		token, username, expiresAt.UTC().Format(time.RFC3339), time.Now().UTC().Format(time.RFC3339))
	return err
}

func (s *SQLiteStore) GetSession(token string) (string, bool) {
	var username, expiresAt string
	err := s.db.QueryRow("SELECT username, expires_at FROM sessions WHERE token=?", token).Scan(&username, &expiresAt)
	if err != nil {
		return "", false
	}
	t, err := time.Parse(time.RFC3339, expiresAt)
	if err != nil || time.Now().UTC().After(t) {
		// expired — clean up
		s.db.Exec("DELETE FROM sessions WHERE token=?", token)
		return "", false
	}
	return username, true
}

func (s *SQLiteStore) DeleteSession(token string) {
	s.db.Exec("DELETE FROM sessions WHERE token=?", token)
}

// ---- Sync History ----

func (s *SQLiteStore) LogSyncStart(meetingKey, sessionKey int) int64 {
	res, err := s.db.Exec("INSERT INTO sync_history (meeting_key, session_key, started_at, status) VALUES (?, ?, ?, 'running')",
		meetingKey, sessionKey, time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		return 0
	}
	id, _ := res.LastInsertId()
	return id
}

func (s *SQLiteStore) LogSyncComplete(id int64, rows int, durationMs int) {
	s.db.Exec("UPDATE sync_history SET status='done', ended_at=?, rows_inserted=?, duration_ms=? WHERE id=?",
		time.Now().UTC().Format(time.RFC3339), rows, durationMs, id)
}

func (s *SQLiteStore) LogSyncError(id int64, errMsg string) {
	s.db.Exec("UPDATE sync_history SET status='error', ended_at=?, error_msg=? WHERE id=?",
		time.Now().UTC().Format(time.RFC3339), errMsg, id)
}

func (s *SQLiteStore) RecentSyncs(limit int) ([]map[string]string, error) {
	rows, err := s.db.Query(`
		SELECT status, meeting_key, session_key, rows_inserted, duration_ms, started_at, error_msg
		FROM sync_history ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []map[string]string
	for rows.Next() {
		var status string
		var mk, sk, ri, dur int
		var start, errMsg sql.NullString
		if err := rows.Scan(&status, &mk, &sk, &ri, &dur, &start, &errMsg); err != nil {
			continue
		}
		m := map[string]string{
			"status":       status,
			"meeting_key":  fmt.Sprintf("%d", mk),
			"session_key":  fmt.Sprintf("%d", sk),
			"rows":         fmt.Sprintf("%d", ri),
			"duration_ms":  fmt.Sprintf("%d", dur),
		}
		if start.Valid {
			m["started_at"] = start.String
		}
		if errMsg.Valid {
			m["error"] = errMsg.String
		}
		result = append(result, m)
	}
	return result, nil
}

func (s *SQLiteStore) SyncCount() int {
	var c int
	s.db.QueryRow("SELECT COUNT(*) FROM sync_history").Scan(&c)
	return c
}

// ---- Activity Log ----

func (s *SQLiteStore) LogActivity(level, msg string) {
	s.db.Exec("INSERT INTO activity_log (timestamp, level, message) VALUES (?, ?, ?)",
		time.Now().UTC().Format("15:04:05"), level, msg)
}

// ---- Settings ----

func (s *SQLiteStore) GetSetting(key string) string {
	var val string
	if err := s.db.QueryRow("SELECT value FROM settings WHERE key=?", key).Scan(&val); err != nil {
		return ""
	}
	return val
}

func (s *SQLiteStore) SetSetting(key, value string) {
	s.db.Exec("INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", key, value)
}

func (s *SQLiteStore) GetAllSettings() (map[string]string, error) {
	rows, err := s.db.Query("SELECT key, value FROM settings")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	settings := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			continue
		}
		settings[k] = v
	}
	return settings, nil
}

func (s *SQLiteStore) ActivityLogCount() int {
	var c int
	s.db.QueryRow("SELECT COUNT(*) FROM activity_log").Scan(&c)
	return c
}

// ---- DB Config (from settings) ----

func (s *SQLiteStore) GetDSN() string {
	host := s.GetSetting("db_host")
	if host == "" {
		host = "localhost"
	}
	port := s.GetSetting("db_port")
	if port == "" {
		port = "5432"
	}
	user := s.GetSetting("db_user")
	if user == "" {
		user = "n8n-workflow"
	}
	pass := s.GetSetting("db_password")
	dbname := s.GetSetting("db_name")
	if dbname == "" {
		dbname = "formula1"
	}
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s", user, pass, host, port, dbname)
}

// Context-bound helpers

func (s *SQLiteStore) LogActivityCtx(ctx context.Context, level, msg string) {
	select {
	case <-ctx.Done():
		return
	default:
	}
	s.db.ExecContext(ctx, "INSERT INTO activity_log (timestamp, level, message) VALUES (?, ?, ?)",
		time.Now().UTC().Format("15:04:05"), level, msg)
}
