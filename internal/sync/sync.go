package sync

import (
	"context"
	"fmt"
	"time"

	"github.com/edsuwarna/f1-data-ingestion/internal/db"
	"github.com/edsuwarna/f1-data-ingestion/internal/fetcher"
	"github.com/edsuwarna/f1-data-ingestion/internal/models"
	"github.com/edsuwarna/f1-data-ingestion/internal/notifier"
)

type Syncer struct {
	fetch  *fetcher.Client
	tsdb   *db.TimescaleStore
	sqlite *db.SQLiteStore
	notif  *notifier.Notifier
}

func New(fetch *fetcher.Client, tsdb *db.TimescaleStore, sqlite *db.SQLiteStore, notif *notifier.Notifier) *Syncer {
	return &Syncer{fetch: fetch, tsdb: tsdb, sqlite: sqlite, notif: notif}
}

// meeting endpoints
type meetingEndpoints struct {
	name       string
	endpoint   string
	fetchAll   bool // fetch all sessions? no = fetch per meeting_key
}

var allEndpoints = []struct {
	name     string
	endpoint string
	ordered  bool // if true, fetch sequentially (metadata first)
}{
	// Phase 1: Metadata
	{name: "drivers", endpoint: "/drivers", ordered: true},
	// Phase 2: Race data
	{name: "laps", endpoint: "/laps", ordered: false},
	{name: "position", endpoint: "/position", ordered: false},
	{name: "intervals", endpoint: "/intervals", ordered: false},
	{name: "pit_stops", endpoint: "/pit", ordered: false},
	{name: "stints", endpoint: "/stints", ordered: false},
	{name: "car_data", endpoint: "/car_data", ordered: false},
	// Phase 3: Supplemental
	{name: "weather", endpoint: "/weather", ordered: false},
	{name: "location", endpoint: "/location", ordered: false},
	{name: "team_radio", endpoint: "/team_radio", ordered: false},
	{name: "race_control", endpoint: "/race_control", ordered: false},
	{name: "overtakes", endpoint: "/overtakes", ordered: false},
}

// SyncMeetings fetches all meetings for the given year and syncs new ones
func (s *Syncer) SyncMeetings(ctx context.Context, year int) error {
	s.LogActivity(ctx, "info", fmt.Sprintf("▶ Starting sync cycle — season %d", year))

	// Fetch all meetings
	var meetings []models.Meeting
	if err := s.fetch.Fetch("/meetings", map[string]string{"year": fmt.Sprintf("%d", year)}, &meetings); err != nil {
		return fmt.Errorf("fetch meetings: %w", err)
	}
	s.LogActivity(ctx, "done", fmt.Sprintf("✓ %d meetings found", len(meetings)))

	// Get existing meeting keys from DB
	existingMeetings, _ := s.tsdb.GetMeetingKeys(ctx)

	synced := 0
	for _, m := range meetings {
		if m.IsCancelled {
			continue
		}
		if err := s.syncMeeting(ctx, m, existingMeetings[m.MeetingKey]); err != nil {
			s.LogActivity(ctx, "error", fmt.Sprintf("✗ Meeting %d (%s) failed: %v", m.MeetingKey, m.MeetingName, err))
			s.notif.Send("✗ %s sync failed: %v", m.MeetingName, err)
			continue
		}
		synced++
	}

	s.LogActivity(ctx, "done", fmt.Sprintf("✓ Cycle complete — %d meetings synced", synced))
	if synced > 0 {
		for _, m := range meetings {
			if m.IsCancelled { continue }
			s.notif.Send("✓ %s done", m.MeetingName)
			break // just notif one for now
		}
	}
	return nil
}

func (s *Syncer) syncMeeting(ctx context.Context, m models.Meeting, exists bool) error {
	// Always insert/update meeting
	if err := s.tsdb.InsertMeeting(ctx, m); err != nil {
		return fmt.Errorf("insert meeting: %w", err)
	}
	s.LogActivity(ctx, "info", fmt.Sprintf("  → %s (%s)", m.MeetingName, m.DateStart.Format("Jan 2")))

	// Fetch sessions
	var sessions []models.Session
	if err := s.fetch.Fetch("/sessions", map[string]string{"meeting_key": fmt.Sprintf("%d", m.MeetingKey)}, &sessions); err != nil {
		return fmt.Errorf("fetch sessions: %w", err)
	}

	// Get existing session keys
	existingSessions, _ := s.tsdb.GetSessionKeysByMeeting(ctx, m.MeetingKey)

	for _, sess := range sessions {
		if err := s.syncSession(ctx, sess, m.MeetingKey, existingSessions[sess.SessionKey]); err != nil {
			s.LogActivity(ctx, "error", fmt.Sprintf("    ✗ session %d (%s): %v", sess.SessionKey, sess.SessionName, err))
			continue
		}
	}

	return nil
}

func (s *Syncer) syncSession(ctx context.Context, sess models.Session, meetingKey int, exists bool) error {
	s.LogActivity(ctx, "info", fmt.Sprintf("  → %s", sess.SessionName))

	// Insert session
	if err := s.tsdb.InsertSession(ctx, sess); err != nil {
		return fmt.Errorf("insert session: %w", err)
	}

	// Track sync in SQLite
	syncID := s.sqlite.LogSyncStart(meetingKey, sess.SessionKey)
	startTime := time.Now()
	totalRows := 0

	// Phase 1: Drivers (ordered — must run first for FK)
	var drivers []models.Driver
	if err := s.fetch.Fetch("/drivers", map[string]string{"session_key": fmt.Sprintf("%d", sess.SessionKey)}, &drivers); err != nil {
		s.sqlite.LogSyncError(syncID, fmt.Sprintf("drivers: %v", err))
		return fmt.Errorf("fetch drivers: %w", err)
	}
	for _, d := range drivers {
		if err := s.tsdb.InsertDriver(ctx, d); err != nil {
			s.LogActivity(ctx, "warn", fmt.Sprintf("    ⚠ driver insert: %v", err))
		}
	}
	totalRows += len(drivers)
	s.LogActivity(ctx, "done", fmt.Sprintf("    ✓ %d drivers", len(drivers)))

	// Phase 2+3: All other endpoints (unordered)
	type endpointTask struct {
		name string
		fn   func() (int, error)
	}

	tasks := []endpointTask{
		{"laps", func() (int, error) {
			var data []models.Lap
			if err := s.fetch.Fetch("/laps", map[string]string{"session_key": fmt.Sprintf("%d", sess.SessionKey)}, &data); err != nil {
				return 0, err
			}
			if err := s.tsdb.InsertLaps(ctx, data, meetingKey, sess.SessionKey); err != nil {
				return 0, err
			}
			return len(data), nil
		}},
		{"position", func() (int, error) {
			var data []models.Position
			if err := s.fetch.Fetch("/position", map[string]string{"session_key": fmt.Sprintf("%d", sess.SessionKey)}, &data); err != nil {
				return 0, err
			}
			if err := s.tsdb.InsertPositions(ctx, data, meetingKey, sess.SessionKey); err != nil {
				return 0, err
			}
			return len(data), nil
		}},
		{"intervals", func() (int, error) {
			var data []models.Interval
			if err := s.fetch.Fetch("/intervals", map[string]string{"session_key": fmt.Sprintf("%d", sess.SessionKey)}, &data); err != nil {
				return 0, err
			}
			if err := s.tsdb.InsertIntervals(ctx, data, meetingKey, sess.SessionKey); err != nil {
				return 0, err
			}
			return len(data), nil
		}},
		{"pit", func() (int, error) {
			var data []models.Pit
			if err := s.fetch.Fetch("/pit", map[string]string{"session_key": fmt.Sprintf("%d", sess.SessionKey)}, &data); err != nil {
				return 0, err
			}
			if err := s.tsdb.InsertPitStops(ctx, data, meetingKey, sess.SessionKey); err != nil {
				return 0, err
			}
			return len(data), nil
		}},
		{"stints", func() (int, error) {
			var data []models.Stint
			if err := s.fetch.Fetch("/stints", map[string]string{"session_key": fmt.Sprintf("%d", sess.SessionKey)}, &data); err != nil {
				return 0, err
			}
			if err := s.tsdb.InsertStints(ctx, data, meetingKey, sess.SessionKey); err != nil {
				return 0, err
			}
			return len(data), nil
		}},
		{"car_data", func() (int, error) {
			var data []models.CarData
			if err := s.fetch.Fetch("/car_data", map[string]string{"session_key": fmt.Sprintf("%d", sess.SessionKey)}, &data); err != nil {
				return 0, err
			}
			if err := s.tsdb.InsertCarData(ctx, data, meetingKey, sess.SessionKey); err != nil {
				return 0, err
			}
			return len(data), nil
		}},
		{"weather", func() (int, error) {
			var data []models.Weather
			if err := s.fetch.Fetch("/weather", map[string]string{"session_key": fmt.Sprintf("%d", sess.SessionKey)}, &data); err != nil {
				return 0, err
			}
			if err := s.tsdb.InsertWeather(ctx, data, meetingKey, sess.SessionKey); err != nil {
				return 0, err
			}
			return len(data), nil
		}},
		{"location", func() (int, error) {
			var data []models.Location
			if err := s.fetch.Fetch("/location", map[string]string{"session_key": fmt.Sprintf("%d", sess.SessionKey)}, &data); err != nil {
				return 0, err
			}
			if err := s.tsdb.InsertLocations(ctx, data, meetingKey, sess.SessionKey); err != nil {
				return 0, err
			}
			return len(data), nil
		}},
		{"team_radio", func() (int, error) {
			var data []models.TeamRadio
			if err := s.fetch.Fetch("/team_radio", map[string]string{"session_key": fmt.Sprintf("%d", sess.SessionKey)}, &data); err != nil {
				return 0, err
			}
			if err := s.tsdb.InsertTeamRadio(ctx, data, meetingKey, sess.SessionKey); err != nil {
				return 0, err
			}
			return len(data), nil
		}},
		{"race_control", func() (int, error) {
			var data []models.RaceControl
			if err := s.fetch.Fetch("/race_control", map[string]string{"session_key": fmt.Sprintf("%d", sess.SessionKey)}, &data); err != nil {
				return 0, err
			}
			if err := s.tsdb.InsertRaceControl(ctx, data, meetingKey, sess.SessionKey); err != nil {
				return 0, err
			}
			return len(data), nil
		}},
		{"overtakes", func() (int, error) {
			var data []models.Overtake
			if err := s.fetch.Fetch("/overtakes", map[string]string{"session_key": fmt.Sprintf("%d", sess.SessionKey)}, &data); err != nil {
				return 0, err
			}
			if err := s.tsdb.InsertOvertakes(ctx, data, meetingKey, sess.SessionKey); err != nil {
				return 0, err
			}
			return len(data), nil
		}},
	}

	// Run all tasks concurrently (endpoints are independent)
	results := make(chan struct {
		name string
		n    int
		err  error
	}, len(tasks))

	for _, t := range tasks {
		go func(t endpointTask) {
			n, err := t.fn()
			results <- struct {
				name string
				n    int
				err  error
			}{t.name, n, err}
		}(t)
	}

	for range tasks {
		res := <-results
		if res.err != nil {
			s.LogActivity(ctx, "warn", fmt.Sprintf("    ⚠ %s: %v", res.name, res.err))
			continue
		}
		if res.n == 0 {
			s.LogActivity(ctx, "warn", fmt.Sprintf("    ⚠ %s empty", res.name))
		} else if res.n < 100 {
			s.LogActivity(ctx, "done", fmt.Sprintf("    ✓ %d %s", res.n, res.name))
		} else {
			s.LogActivity(ctx, "done", fmt.Sprintf("    ✓ %s (%d rows)", res.name, res.n))
		}
		totalRows += res.n
	}

	duration := time.Since(startTime)
	s.sqlite.LogSyncComplete(syncID, totalRows, int(duration.Milliseconds()))
	s.LogActivity(ctx, "done", fmt.Sprintf("  ✓ session %d · %d rows (%.1fs)", sess.SessionKey, totalRows, duration.Seconds()))

	return nil
}

func (s *Syncer) ResyncMeeting(ctx context.Context, meetingKey int, year int) error {
	var meetings []models.Meeting
	if err := s.fetch.Fetch("/meetings", map[string]string{"year": fmt.Sprintf("%d", year)}, &meetings); err != nil {
		return fmt.Errorf("fetch meetings: %w", err)
	}
	for _, m := range meetings {
		if m.MeetingKey == meetingKey {
			return s.syncMeeting(ctx, m, false)
		}
	}
	return fmt.Errorf("meeting %d not found", meetingKey)
}

func (s *Syncer) LogActivity(ctx context.Context, level, msg string) {
	s.sqlite.LogActivity(level, msg)
}
