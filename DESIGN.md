---
# F1 Ingester — Design System
# GitHub dark (#0d1117) + gold accent (#f0a500)
# Inspired by Hermes WebUI (get-hermes.ai)

tokens:
  colors:
    # ───── Background ─────
    bg-primary:      { value: "#0d1117" }
    bg-secondary:    { value: "#161b22" }
    bg-tertiary:     { value: "#21262d" }
    bg-card:         { value: "#161b22" }
    bg-card-hover:   { value: "#1c2128" }
    bg-log:          { value: "#0a0d12" }

    # ───── Border ─────
    border:          { value: "#30363d" }
    border-hover:    { value: "#484f58" }

    # ───── Text ─────
    text-primary:    { value: "#e6edf3" }
    text-secondary:  { value: "#8b949e" }
    text-muted:      { value: "#6e7681" }

    # ───── Accent (gold) ─────
    accent:          { value: "#f0a500" }
    accent-dim:      { value: "#c88800" }
    accent-subtle:   { value: "rgba(240, 165, 0, 0.08)" }
    accent-glow:     { value: "rgba(240, 165, 0, 0.15)" }

    # ───── Semantic ─────
    green:           { value: "#3fb950" }
    red:             { value: "#f85149" }
    blue:            { value: "#58a6ff" }
    purple:          { value: "#bc8cff" }

  typography:
    font-family:
      primary:       { value: "'Inter', system-ui, -apple-system, 'Segoe UI', sans-serif" }
      mono:          { value: "'JetBrains Mono', ui-monospace, 'SF Mono', monospace" }
    font-weight:
      normal:        { value: 400 }
      medium:        { value: 500 }
      semibold:      { value: 600 }
      bold:          { value: 700 }

  radius:
    sm:              { value: 6px }
    md:              { value: 8px }
    lg:              { value: 12px }

  shadow:
    card:            { value: "0 1px 3px rgba(0,0,0,0.4), 0 4px 16px rgba(0,0,0,0.3)" }
    elevated:        { value: "0 8px 32px rgba(0,0,0,0.5)" }

  spacing:
    xs:              { value: 4px }
    sm:              { value: 8px }
    md:              { value: 12px }
    lg:              { value: 16px }
    xl:              { value: 24px }
    xxl:             { value: 32px }

  sizing:
    sidebar:         { value: 240px }
    nav-height:      { value: 64px }
    log-height:      { value: 280px }

  # ───── Component tokens ─────
  components:
    badge:
      idle:          { bg: "rgba(63,185,80,0.12)", text: "#3fb950", border: "rgba(63,185,80,0.2)" }
      syncing:       { bg: "rgba(240,165,0,0.12)", text: "#f0a500", border: "rgba(240,165,0,0.2)" }
    btn-primary:
      bg:            { value: "#f0a500" }
      text:          { value: "#0d1117" }
      hover-bg:      { value: "#c88800" }
    btn-secondary:
      bg:            { value: "#21262d" }
      text:          { value: "#8b949e" }
      border:        { value: "#30363d" }
      hover-bg:      { value: "#1c2128" }
      hover-text:    { value: "#e6edf3" }
      hover-border:  { value: "#484f58" }
    nav-item:
      active-bg:     { value: "rgba(240, 165, 0, 0.08)" }
      active-text:   { value: "#f0a500" }
    mt-dot:
      full:          { bg: "#3fb950", glow: "rgba(63,185,80,0.4)" }
      partial:       { bg: "#f0a500" }
      pending:       { bg: "#21262d" }
    stat-value:
      accent:        { value: "#f0a500" }
      blue:          { value: "#58a6ff" }
      green:         { value: "#3fb950" }

  # ───── Environment markers ─────
  databases:
    timescale:
      label:         { value: "F1 data" }
      tables:        { value: "meetings, sessions, drivers, laps, position, intervals, pit_stops, stints, car_data, weather, location, team_radio, race_control, overtakes" }
    sqlite:
      label:         { value: "Operational" }
      tables:        { value: "sync_history, activity_log, settings" }

  # ───── Auth ─────
  auth:
    method:          { value: "Basic Auth" }
    config:          { value: "DASHBOARD_USER + DASHBOARD_PASS_HASH (bcrypt)" }
---
# F1 Ingester — Design System

## 1. Visual Identity

Dark-mode-native dashboard untuk monitoring data ingestion F1. Visual identity terinspirasi dari Hermes WebUI dan GitHub dark mode — **near-black** (`#0d1117`) sebagai fondasi, dengan **gold** (`#f0a500`) sebagai accent yang memberikan aksen hangat tanpa meninggalkan kesan technical.

The interface feels like a terminal that evolved into a proper dashboard — setiap element hadir dengan alasan, tidak ada dekorasi yang tidak perlu. Borders are barely visible (`#30363d`), text hierarchy dibangun melalui opacity (bukan color variation), dan informasi disajikan dalam compact layout.

## 2. Layout

**Two-column layout** dengan sidebar navigasi:
- **Sidebar** (240px): Logo + navigasi + status koneksi
- **Main** (flex 1): Header + stats row + content grid
- **Grid 2-column**: Kiri (tables, meetings list) — Kanan (activity log, sync history, actions)

## 3. Typography

| Level | Font | Weight | Size | Letter-spacing | Use |
|-------|------|--------|------|----------------|-----|
| Heading 1 | Inter | 600 | 24px | -0.4px | Page title |
| Heading 2 | Inter | 600 | 18px | — | Section title |
| Stat value | Inter | 600 | 28px | -0.75px | Metric display |
| Body | Inter | 400 | 14px | — | Content |
| Label | Inter | 500 | 12px | 0.5px (uppercase) | Card headers, tags |
| Mono | JetBrains Mono | 400 | 11.5px | — | Log, timestamps, codes |
| Muted | Inter | 400 | 11-12px | — | Timestamps, hints |

## 4. Color Usage

### Background Hierarchy
- `bg-primary` (`#0d1117`): Page canvas
- `bg-secondary` (`#161b22`): Sidebar, cards
- `bg-tertiary` (`#21262d`): Input fields, hover states
- `bg-card-hover` (`#1c2128`): Card row hover
- `bg-log` (`#0a0d12`): Log terminal background

### Accent (Gold — `#f0a500`)
- **Primary CTA**: Sync button, logo mark, active nav item
- **Warning/attention**: Partial sync status, log warnings
- **Stats**: Meetings count highlight

### Semantic Colors
- **Green** (`#3fb950`): Success indicators, full sync dot
- **Red** (`#f85149`): Error dot, error logs
- **Blue** (`#58a6ff`): Session count, progress bars

## 5. Components

### Cards
- Background `#161b22`, border `#30363d`, radius 12px
- Header: uppercase label (12px muted) + inline action
- Body: rows with hover state `#1c2128`
- No shadow, flat design — border-only separation

### Table Row
- 2-col: label (left, text-secondary) + count/bar (right)
- Hover: bg-card-hover
- Border-bottom separator `#30363d`

### Meetings List
- Dot indicator: green (full), gold (partial), dark (pending)
- Dot glow on green for subtle visual emphasis
- Meeting name (flex 1), date (muted), count (muted)
- Hidden action button on hover

### Badge (Status)
- Small pill 12px, 100px border-radius
- Idle: green text/border on transparent bg
- Syncing: gold text/border + animated dot (pulse 1.4s)

### Buttons
- Primary: gold bg `#f0a500` → dark bg text `#0d1117`
- Secondary: tertiary bg + border, muted text → hover lighten
- Small variant: 4px padding, 12px font for inline actions

### Log Terminal
- Background `#0a0d12`, JetBrains Mono 11.5px
- Timestamp: text-muted fixed-width prefix
- Log levels: info (text-secondary), done (green), warn (gold), error (red)
- 280px height, scrollbar tipis 4px

## 6. Data Architecture (Visual)

Dua sumber data yang ditampilkan di dashboard:

**TimescaleDB** (F1 data — external container):
- Race data: laps, position, intervals, pit_stops, stints, car_data
- Supplemental: weather, race_control, overtakes
- Metadata: meetings, sessions, drivers
- Display: table list per tabel + row count

**SQLite** (operational — local file `/data/ingester.db`):
- sync_history: riwayat per sync (meeting, rows, duration, status)
- activity_log: log entries persistent
- settings: key-value config
- Display: separate card with tag `[ops]`, sync history panel

## 7. Responsive Behavior

- Breakpoint 1100px: grid2 collapses to single column
- Breakpoint 800px: 4-col stats → 2-col stats
- Sidebar tetap visible di semua ukuran (dashboard internal, bukan mobile-first)

## 8. Accessibility

- Contrast ratio ≥ 4.5:1 untuk text (text-primary #e6edf3 on #0d1117 = 13.3:1 ✅)
- Text-secondary (#8b949e on #0d1117 = 6.7:1 ✅ untuk body text)
- Gold accent maintain contrast sebagai bg untuk CTA buttons
- Focus states: border-accent on input fields
- Font-size minimum 11px (log timestamp) yang acceptable untuk dashboard internal

## 9. File Locations

```
f1-data-ingestion/
├── internal/web/
│   ├── templates/     # HTML templates (HTMX partials)
│   ├── static/        # CSS minimal (embedded in Go binary)
│   ├── auth.go        # Basic Auth middleware
│   └── handler.go     # Route handlers
├── internal/db/
│   ├── timescale.go   # TimescaleDB queries
│   └── sqlite.go      # SQLite queries (sync_history, log, settings)
├── internal/notifier/ # Discord webhook, Slack webhook, Telegram bot
├── mockup-dashboard.html   # Design mockup
├── arsitektur.md           # Architecture documentation
└── DESIGN.md               # Design tokens & system (this file)
```
