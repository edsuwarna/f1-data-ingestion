package db

import (
	"context"
	"fmt"
	"time"

	"github.com/edsuwarna/f1-data-ingestion/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TimescaleStore struct {
	pool *pgxpool.Pool
}

func NewTimescale(dsn string) (*TimescaleStore, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping: %w", err)
	}

	return &TimescaleStore{pool: pool}, nil
}

func (s *TimescaleStore) Close() {
	s.pool.Close()
}

func (s *TimescaleStore) Pool() *pgxpool.Pool {
	return s.pool
}

// ---- Meetings ----

func (s *TimescaleStore) GetMeetingKeys(ctx context.Context) (map[int]bool, error) {
	rows, err := s.pool.Query(ctx, "SELECT meeting_key FROM meetings")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	keys := make(map[int]bool)
	for rows.Next() {
		var k int
		if err := rows.Scan(&k); err != nil {
			return nil, err
		}
		keys[k] = true
	}
	return keys, nil
}

func (s *TimescaleStore) InsertMeeting(ctx context.Context, m models.Meeting) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO meetings (meeting_key, meeting_name, meeting_official_name, location,
			country_key, country_code, country_name, country_flag, circuit_key,
			circuit_short_name, circuit_type, circuit_info_url, circuit_image,
			gmt_offset, date_start, date_end, year, is_cancelled)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14::interval,$15,$16,$17,$18)
		ON CONFLICT (meeting_key) DO UPDATE SET
			meeting_name=EXCLUDED.meeting_name,
			meeting_official_name=EXCLUDED.meeting_official_name,
			date_end=EXCLUDED.date_end,
			is_cancelled=EXCLUDED.is_cancelled
	`, m.MeetingKey, m.MeetingName, m.MeetingOfficialName, m.Location,
		m.CountryKey, m.CountryCode, m.CountryName, m.CountryFlag, m.CircuitKey,
		m.CircuitShortName, m.CircuitType, m.CircuitInfoURL, m.CircuitImage,
		m.GMTOffset, m.DateStart, m.DateEnd, m.Year, m.IsCancelled)
	return err
}

// ---- Sessions ----

func (s *TimescaleStore) GetSessionKeysByMeeting(ctx context.Context, meetingKey int) (map[int]bool, error) {
	rows, err := s.pool.Query(ctx, "SELECT session_key FROM sessions WHERE meeting_key=$1", meetingKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	keys := make(map[int]bool)
	for rows.Next() {
		var k int
		if err := rows.Scan(&k); err != nil {
			return nil, err
		}
		keys[k] = true
	}
	return keys, nil
}

func (s *TimescaleStore) InsertSession(ctx context.Context, sess models.Session) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO sessions (session_key, session_type, session_name, date_start, date_end,
			meeting_key, circuit_key, circuit_short_name, country_key, country_code,
			country_name, location, gmt_offset, year, is_cancelled)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13::interval,$14,$15)
		ON CONFLICT (session_key) DO UPDATE SET
			date_start=EXCLUDED.date_start,
			date_end=EXCLUDED.date_end,
			is_cancelled=EXCLUDED.is_cancelled
	`, sess.SessionKey, sess.SessionType, sess.SessionName, sess.DateStart, sess.DateEnd,
		sess.MeetingKey, sess.CircuitKey, sess.CircuitShortName, sess.CountryKey, sess.CountryCode,
		sess.CountryName, sess.Location, sess.GMTOffset, sess.Year, false)
	return err
}

// ---- Drivers ----

func (s *TimescaleStore) InsertDriver(ctx context.Context, d models.Driver) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO drivers (meeting_key, session_key, driver_number, broadcast_name,
			full_name, name_acronym, team_name, team_colour, first_name, last_name,
			headshot_url, country_code)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		ON CONFLICT (meeting_key, session_key, driver_number) DO UPDATE SET
			full_name=EXCLUDED.full_name,
			team_name=EXCLUDED.team_name,
			team_colour=EXCLUDED.team_colour
	`, d.MeetingKey, d.SessionKey, d.DriverNumber, d.FullName,
		d.FullName, d.NameAcronym, d.TeamName, d.TeamColour, d.FirstName, d.LastName,
		d.HeadshotURL, d.CountryCode)
	return err
}

// ---- Laps ----

func (s *TimescaleStore) InsertLaps(ctx context.Context, laps []models.Lap, meetingKey, sessionKey int) error {
	if len(laps) == 0 {
		return nil
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, l := range laps {
		if _, err := tx.Exec(ctx, `
			INSERT INTO laps (meeting_key, session_key, driver_number, lap_number,
				duration_sector_1, duration_sector_2, duration_sector_3,
				i1_speed, i2_speed, is_pit_out_lap, lap_duration,
				segments_sector_1, segments_sector_2, segments_sector_3)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
			ON CONFLICT (session_key, driver_number, lap_number) DO NOTHING
		`, meetingKey, sessionKey, l.DriverNumber, l.LapNumber,
			l.Seg1Time, l.Seg2Time, l.Seg3Time,
			l.I1Speed, l.I2Speed, l.IsPitOutLap, l.LapDuration,
			intSlice(l.Seg1Medium), intSlice(l.Seg2Medium), intSlice(l.Seg3Medium)); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// ---- Position ----

func (s *TimescaleStore) InsertPositions(ctx context.Context, positions []models.Position, meetingKey, sessionKey int) error {
	if len(positions) == 0 {
		return nil
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, p := range positions {
		if _, err := tx.Exec(ctx, `
			INSERT INTO position (date, session_key, meeting_key, driver_number, position)
			VALUES ($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING
		`, p.Date, sessionKey, meetingKey, p.DriverNumber, p.Position); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// ---- Intervals ----

func (s *TimescaleStore) InsertIntervals(ctx context.Context, intervals []models.Interval, meetingKey, sessionKey int) error {
	if len(intervals) == 0 {
		return nil
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, iv := range intervals {
		if _, err := tx.Exec(ctx, `
			INSERT INTO intervals (date, session_key, meeting_key, driver_number, gap_to_leader, interval)
			VALUES ($1,$2,$3,$4,$5,$6) ON CONFLICT DO NOTHING
		`, iv.Date, sessionKey, meetingKey, iv.DriverNumber, iv.GapToFront, iv.Interval); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// ---- Pit Stops ----

func (s *TimescaleStore) InsertPitStops(ctx context.Context, pits []models.Pit, meetingKey, sessionKey int) error {
	if len(pits) == 0 {
		return nil
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, p := range pits {
		if _, err := tx.Exec(ctx, `
			INSERT INTO pit_stops (date, session_key, meeting_key, driver_number, lap_number, pit_duration, lane_duration, stop_duration)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
			ON CONFLICT (session_key, driver_number, date) DO UPDATE SET pit_duration=EXCLUDED.pit_duration
		`, p.Date, sessionKey, meetingKey, p.DriverNumber, p.LapNumber,
			p.PitDuration, p.PitDuration, p.Duration); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// ---- Stints ----

func (s *TimescaleStore) InsertStints(ctx context.Context, stints []models.Stint, meetingKey, sessionKey int) error {
	if len(stints) == 0 {
		return nil
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, st := range stints {
		if _, err := tx.Exec(ctx, `
			INSERT INTO stints (meeting_key, session_key, stint_number, driver_number, lap_start, lap_end, compound, tyre_age_at_start)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
			ON CONFLICT (session_key, driver_number, stint_number) DO UPDATE SET
				lap_end=EXCLUDED.lap_end, compound=EXCLUDED.compound
		`, meetingKey, sessionKey, st.Stint, st.DriverNumber, st.LapStart, st.LapEnd, st.Compound, st.TyresAge); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// ---- Car Data ----

func (s *TimescaleStore) InsertCarData(ctx context.Context, carData []models.CarData, meetingKey, sessionKey int) error {
	if len(carData) == 0 {
		return nil
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, c := range carData {
		if _, err := tx.Exec(ctx, `
			INSERT INTO car_data (date, session_key, meeting_key, driver_number, speed, n_gear, drs, throttle, brake, rpm)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) ON CONFLICT DO NOTHING
		`, c.Date, sessionKey, meetingKey, c.DriverNumber,
			f64ToIntPtr(c.Speed), c.Gear, c.DRS,
			f64ToIntPtr(c.Throttle), f64ToIntPtr(c.Brake), c.RPM); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// ---- Weather ----

func (s *TimescaleStore) InsertWeather(ctx context.Context, weather []models.Weather, meetingKey, sessionKey int) error {
	if len(weather) == 0 {
		return nil
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, w := range weather {
		rain := 0
		if w.Rainfall {
			rain = 1
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO weather (date, session_key, meeting_key, air_temperature, humidity, pressure, rainfall,
				track_temperature, wind_direction, wind_speed)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) ON CONFLICT DO NOTHING
		`, w.Date, sessionKey, meetingKey, w.AirTemp, w.Humidity, w.Pressure, rain,
			w.TrackTemp, f64ToIntPtr(w.WindDirection), w.WindSpeed); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// ---- Location ----

func (s *TimescaleStore) InsertLocations(ctx context.Context, locations []models.Location, meetingKey, sessionKey int) error {
	if len(locations) == 0 {
		return nil
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, l := range locations {
		if _, err := tx.Exec(ctx, `
			INSERT INTO location (date, session_key, meeting_key, driver_number, x, y, z)
			VALUES ($1,$2,$3,$4,$5,$6,$7) ON CONFLICT DO NOTHING
		`, l.Date, sessionKey, meetingKey, l.DriverNumber,
			f64ToIntPtr(l.X), f64ToIntPtr(l.Y), f64ToIntPtr(l.Z)); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// ---- Team Radio ----

func (s *TimescaleStore) InsertTeamRadio(ctx context.Context, radios []models.TeamRadio, meetingKey, sessionKey int) error {
	if len(radios) == 0 {
		return nil
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, r := range radios {
		if _, err := tx.Exec(ctx, `
			INSERT INTO team_radio (meeting_key, session_key, driver_number, date, recording_url)
			VALUES ($1,$2,$3,$4,$5)
			ON CONFLICT (session_key, driver_number, date) DO NOTHING
		`, meetingKey, sessionKey, r.DriverNumber, r.Date, r.RecordingURL); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// ---- Race Control ----

func (s *TimescaleStore) InsertRaceControl(ctx context.Context, rc []models.RaceControl, meetingKey, sessionKey int) error {
	if len(rc) == 0 {
		return nil
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, r := range rc {
		dn := 0
		if r.DriverKey != nil {
			dn = *r.DriverKey
		}
		ln := 0
		if r.LapNumber != nil {
			ln = *r.LapNumber
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO race_control (meeting_key, session_key, date, driver_number, lap_number, category, flag, scope, sector, message)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
			ON CONFLICT (session_key, date) DO UPDATE SET message=EXCLUDED.message
		`, meetingKey, sessionKey, r.Date, dn, ln, r.Category, r.Flag, r.Scope, r.Sector, r.Message); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// ---- Overtakes ----

func (s *TimescaleStore) InsertOvertakes(ctx context.Context, overtakes []models.Overtake, meetingKey, sessionKey int) error {
	if len(overtakes) == 0 {
		return nil
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, o := range overtakes {
		if _, err := tx.Exec(ctx, `
			INSERT INTO overtakes (meeting_key, session_key, date, overtaking_driver_number, overtaken_driver_number, position)
			VALUES ($1,$2,$3,$4,$5,$6)
			ON CONFLICT (session_key, date, overtaking_driver_number, overtaken_driver_number) DO NOTHING
		`, meetingKey, sessionKey, o.Date, o.DriverNumber, o.DriverNumber, nil); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// ---- Row counts ----

func (s *TimescaleStore) RowCounts(ctx context.Context) (map[string]int, error) {
	tables := []string{"meetings", "sessions", "drivers", "laps", "position", "intervals",
		"pit_stops", "stints", "car_data", "weather", "location", "team_radio",
		"race_control", "overtakes"}
	counts := make(map[string]int, len(tables))

	for _, t := range tables {
		var c int
		if err := s.pool.QueryRow(ctx, "SELECT COUNT(*) FROM "+t).Scan(&c); err != nil {
			counts[t] = -1
			continue
		}
		counts[t] = c
	}
	return counts, nil
}

func (s *TimescaleStore) LatestSessionEnd(ctx context.Context) (string, error) {
	var t string
	err := s.pool.QueryRow(ctx, "SELECT MAX(date_end)::text FROM sessions").Scan(&t)
	if err != nil {
		return "", err
	}
	return t, nil
}

// ---- helpers ----

func f64ToIntPtr(v *float64) *int {
	if v == nil {
		return nil
	}
	iv := int(*v)
	return &iv
}

func intSlice(v *int) []int {
	if v == nil {
		return nil
	}
	return []int{*v}
}
