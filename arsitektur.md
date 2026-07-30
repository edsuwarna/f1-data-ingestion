# F1 Data Ingestion — Architecture

## 📦 Modular Monolith — Package Structure

```
f1-data-ingestion/
├── cmd/ingester/          # Entrypoint: main.go
│
├── internal/
│   ├── config/            # Env loading (.env)
│   ├── models/            # Struct mapping OpenF1 API ↔ DB + SQLite
│   ├── fetcher/           # HTTP client to OpenF1 API + rate limiter
│   ├── db/
│   │   ├── timescale.go   # TimescaleDB connection + batch insert (F1 data)
│   │   └── sqlite.go      # SQLite connection + operational (log, metadata)
│   ├── sync/              # Orchestrator: sync order per session
│   ├── scheduler/         # Daemon loop: polling, race weekend detection
│   ├── notifier/          # Notification: Discord webhook, Slack webhook, Telegram bot
│   ├── store/             # In-memory state: last sync, errors
│   └── web/
│       ├── auth.go        # Basic Auth middleware (env var)
│       ├── handler.go     # HTTP handler + HTMX endpoints
│       ├── templates/     # HTML templates (HTMX)
│       └── static/        # Minimal CSS
│
├── Dockerfile
├── docker-compose.yml
├── .env.example
├── go.mod / go.sum
└── arsitektur.md
```

**1 binary, 1 container.** Each package has 1 responsibility.

---

## 🗄️ Dual Database Strategy

| Database | Location | Contents | Backup |
|----------|----------|----------|--------|
| **TimescaleDB** | External container (`postgre-timescaledb`) | F1 data: meetings, sessions, laps, position, intervals, pit_stops, stints, car_data, weather, location, team_radio, race_control, overtakes | Standard DB backup |
| **SQLite** | Local container file (`/data/ingester.db`) | Operational: sync_history, activity_log, settings | Docker volume mount |

**Why separate?**
- TimescaleDB stores **pure F1 data** — clean, no operational noise
- SQLite stores **ingester operational data** — sync logs, error history, metadata
- Failure in one doesn't affect the other
- SQLite file mounted via Docker volume → survives container restart

### SQLite Schema

```sql
CREATE TABLE sync_history (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    meeting_key INTEGER NOT NULL,
    session_key INTEGER,
    started_at  TEXT NOT NULL,       -- ISO 8601
    ended_at    TEXT,
    status      TEXT NOT NULL,       -- 'running', 'done', 'error'
    rows_inserted INTEGER DEFAULT 0,
    duration_ms  INTEGER DEFAULT 0,
    error_msg   TEXT
);

CREATE TABLE activity_log (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    timestamp   TEXT NOT NULL,       -- ISO 8601
    level       TEXT NOT NULL,       -- 'info', 'done', 'warn', 'error'
    message     TEXT NOT NULL
);

CREATE TABLE settings (
    key         TEXT PRIMARY KEY,
    value       TEXT NOT NULL
);
```

---

## 🔄 Data Flow

```
                           ┌─────────────────────────┐
                           │     SQLite (internal)    │
                           │  ┌───────────────────┐  │
                           │  │ sync_history      │  │
                  log ───► │  │ activity_log      │  │
                  status   │  └───────────────────┘  │
                           └─────────────────────────┘


┌──────────┐       GET /v1/...        ┌───────────────┐
│ OpenF1   │ ◄────────────────────── │   Fetcher      │
│ API      │       rate-limited       │   (Client)     │
│          │       jitter delay       │                │
│          │       exponential backoff│                │
└──────────┘                          └───────┬───────┘
                                              │ []Meeting, []Session, []Driver, dll
                                              ▼
                                    ┌───────────────────┐
                                    │   Sync            │
                                    │   Orchestrator    │
                                    │                   │
                                    │ 1. Meetings       │
                                    │ 2. Sessions       │
                                    │ 3. Drivers        │
                                    │ 4. Laps (batch)   │
                                    │ 5. Position       │
                                    │ 6. Intervals      │
                                    │ 7. Pit            │
                                    │ 8. Stints         │
                                    │ 9. Car Data       │
                                    │ 10. Weather       │
                                    │ 11. Location      │
                                    │ 12. Team Radio    │
                                    │ 13. Race Control  │
                                    │ 14. Overtakes     │
                                    └────────┬──────────┘
                                             │ batch INSERT
                                             ▼
                                    ┌───────────────────┐
                                    │   TimescaleDB     │
                                    │   (formula1)      │
                                    │   17 tabel        │
                                    │   data F1 saja    │
                                    └───────────────────┘
                                             ▲
                                             │ query
                                    ┌────────┴──────────┐
                                    │                   │
                                    ▼                   ▼
                            ┌──────────────┐   ┌──────────────┐
                            │   Store      │   │   Web        │
                            │ (in-memory   │   │ (HTMX + SSE) │
                            │  state)      │   │ Dashboard    │
                            └──────────────┘   └──────┬───────┘
                                                      │ Basic Auth
                                                      ▼
                                              ┌──────────────┐
                                              │  Browser     │
                                              │  (user)      │
                                              └──────────────┘
```

---

## 📬 Notifications

Notifier sends alerts on sync completion, errors, and status updates.

### Supported Channels

| Channel | Method | Config Stored In |
|---------|--------|------------------|
| **Discord** | Webhook URL | SQLite `settings` table |
| **Slack** | Webhook URL | SQLite `settings` table |
| **Telegram** | Bot Token + Chat ID | SQLite `settings` table |

### Events That Trigger Notifications

| Event | Level | Message |
|-------|-------|---------|
| Sync cycle complete | `success` | "✓ Meeting X done — N new rows across M sessions" |
| Sync error | `error` | "✗ Meeting X session Y failed: {error}" |
| Multiple consecutive errors | `critical` | "⚠️ 5 consecutive sync failures, check ingester" |
| Ingester start/stop | `info` | "🟢 F1 Ingester started — season 2026" |

Each channel gets the same message format — plain text for Telegram, rich embeds for Discord/Slack.

### Configuration via Dashboard

Notification settings are configured from the dashboard **Settings** page, not env vars.

```
Settings page (/settings)
├── Discord Webhook URL  [input]  [Test] [Save]
├── Slack Webhook URL    [input]  [Test] [Save]
├── Telegram Bot Token   [input]
└── Telegram Chat ID     [input]  [Test] [Save]
```

- Changes take effect immediately — no container restart needed
- Config is persisted in SQLite `settings` table
- Each channel has a **Test** button to send a test message
- Leave a field empty to disable that channel

### SQLite Settings Keys

| Key | Description |
|-----|-------------|
| `notify_discord_webhook` | Discord webhook URL |
| `notify_slack_webhook` | Slack webhook URL |
| `notify_telegram_token` | Telegram bot token |
| `notify_telegram_chat_id` | Telegram chat ID |

---

## 🔐 Authentication

**Basic Auth** via Go middleware — credential dari environment variable:

```
DASHBOARD_USER=admin
DASHBOARD_PASS=...  # bcrypt hash
```

- Semua route `/` dan `/api/*` dilindungi Basic Auth
- Login muncul popup browser native (built-in browser basic auth)
- Password disimpan **bcrypt hash** di `.env`, bukan plain text
- **Kenapa Basic Auth?** — sederhana, ga perlu session, ga perlu cookies, ga perlu login page, browser native handle popup-nya

---

## ⏰ Scheduler Logic

```
LOOP:
│
├─► Cek DB → ambil meeting_key & session_key terakhir dari SQLite
│
├─► FETCH /meetings?year=2026
│   │
│   ├─► Ada meeting baru? → SYNC FULL
│   │     ├─► Ambil sessions
│   │     ├─► Per session:
│   │     │   ├─► Ambil drivers
│   │     │   ├─► Ambil laps
│   │     │   ├─► Ambil position
│   │     │   ├─► Ambil intervals
│   │     │   ├─► Ambil pit
│   │     │   ├─► Ambil stints
│   │     │   ├─► Ambil car_data
│   │     │   ├─► Ambil weather
│   │     │   ├─► Ambil location
│   │     │   ├─► Ambil team_radio
│   │     │   ├─► Ambil race_control
│   │     │   └─► Ambil overtakes
│   │     └─► Log ke SQLite sync_history + activity_log
│   │
│   ├─► Session udah ada? → SKIP
│   ├─► Session masih berlangsung? → RE-SYNC
│   │
│   └─► Tiap selesai → update SQLite + in-memory store
│
├─► SLEEP:
│     ├─► Ada session aktif / race weekend → 60 detik
│     ├─► Hari biasa (off-season) → 30 menit
│     └─► Error → exponential backoff
│
└─► BALIK LOOP
```

**Deteksi Race Weekend:**
- Cek session terdekat via OpenF1 API
- Kalo ada → mode aktif (poll 60s)
- Kalo libur panjang → mode idle (poll 30m)

---

## 🌐 Web Dashboard — Routes

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/` | ✅ | Main dashboard (HTMX) |
| GET | `/settings` | ✅ | Notification & config page |
| GET | `/status` | ✅ | JSON → sync state, last time, errors |
| GET | `/logs` | ✅ | SSE stream → real-time log |
| GET | `/tables` | ✅ | HTML partial → row counts per table |
| GET | `/history` | ✅ | HTML partial → sync history from SQLite |
| POST | `/sync` | ✅ | Trigger full sync of new meetings |
| POST | `/resync/{meeting}` | ✅ | Resync a specific meeting |
| POST | `/settings/notify` | ✅ | Save notification config to SQLite |
| POST | `/settings/notify/test` | ✅ | Send test notification to a channel |

---

## 🐳 Container & Environment

**Dockerfile:**
```dockerfile
FROM golang:1.23 AS builder
WORKDIR /app
COPY go.* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /ingester ./cmd/ingester

FROM gcr.io/distroless/static-debian12
COPY --from=builder /ingester /ingester
COPY --from=builder /app/internal/web/templates /templates
EXPOSE 8080
ENTRYPOINT ["/ingester"]
```

**docker-compose.yml:**
```yaml
services:
  f1-ingester:
    build: .
    container_name: f1-ingester
    restart: unless-stopped
    ports:
      - "8080:8080"
    env_file: .env
    volumes:
      - ./data:/data     # SQLite persistent
    networks:
      - default

volumes:
  data:

networks:
  default:
    external: true
    name: dokploy-network
```

**.env:**
```
# TimescaleDB
DB_HOST=postgre-timescaledb
DB_PORT=5432
DB_USER=n8n-workflow
DB_PASSWORD=...
DB_NAME=formula1

# OpenF1
SYNC_YEAR=2026
OPENF1_BASE_URL=https://api.openf1.org/v1

# Ingestion
PORT=8080
WORKER_POOL=5
REQUEST_DELAY_MS=300
POLL_IDLE_SEC=1800
POLL_ACTIVE_SEC=60

# Dashboard Auth
DASHBOARD_USER=f1admin
DASHBOARD_PASS_HASH=...  # bcrypt hash

# SQLite
SQLITE_PATH=/data/ingester.db
```

---

## ⚠️ Error Handling Strategy

| Error | Tindakan |
|-------|----------|
| HTTP 429 (rate limit) | Exponential backoff: 1s → 2s → 4s → max 60s |
| HTTP 5xx | Retry 3x, delay 5s, catat ke SQLite |
| Network timeout | Retry 2x, skip & log ke SQLite |
| DB connection lost | Reconnect pool (pgx pool handle otomatis) |
| JSON decode error | Log warning, skip row, lanjut |
| SQLite error | Log ke in-memory fallback |

---

## 📊 Anticipated Volume

| Database | Tabel | Estimasi Baris/Musim |
|----------|-------|---------------------|
| TimescaleDB | intervals | ~600K |
| TimescaleDB | laps | ~25K |
| TimescaleDB | position | ~19K |
| TimescaleDB | lainnya | ~90K |
| **Total F1** | **14 tabel** | **~734K-1M** |
| SQLite | sync_history | ~500 (per meeting+sessions) |
| SQLite | activity_log | ~10K (rolling, auto-clean) |
