package models

import "time"

// ---- OpenF1 API Response Types ----

type Meeting struct {
	MeetingKey         int       `json:"meeting_key"`
	MeetingName        string    `json:"meeting_name"`
	MeetingOfficialName string   `json:"meeting_official_name"`
	Location           string    `json:"location"`
	CountryKey         int       `json:"country_key"`
	CountryCode        string    `json:"country_code"`
	CountryName        string    `json:"country_name"`
	CountryFlag        string    `json:"country_flag"`
	CircuitKey         int       `json:"circuit_key"`
	CircuitShortName   string    `json:"circuit_short_name"`
	CircuitType        string    `json:"circuit_type"`
	CircuitInfoURL     string    `json:"circuit_info_url"`
	CircuitImage       string    `json:"circuit_image"`
	GMTOffset          string    `json:"gmt_offset"`
	DateStart          time.Time `json:"date_start"`
	DateEnd            time.Time `json:"date_end"`
	Year               int       `json:"year"`
	IsCancelled        bool      `json:"is_cancelled"`
}

type Session struct {
	SessionKey     int       `json:"session_key"`
	MeetingKey     int       `json:"meeting_key"`
	SessionName    string    `json:"session_name"`
	SessionType    string    `json:"session_type"`
	DateStart      time.Time `json:"date_start"`
	DateEnd        time.Time `json:"date_end"`
	GMTOffset      string    `json:"gmt_offset"`
	Year           int       `json:"year"`
	CircuitKey     int       `json:"circuit_key"`
	CircuitShortName string  `json:"circuit_short_name"`
	CountryKey     int       `json:"country_key"`
	CountryCode    string    `json:"country_code"`
	CountryName    string    `json:"country_name"`
	Location       string    `json:"location"`
	MeetingName    string    `json:"meeting_name"`
}

type Driver struct {
	DriverKey      int    `json:"driver_key"`
	SessionKey     int    `json:"session_key"`
	MeetingKey     int    `json:"meeting_key"`
	NameAcronym    string `json:"name_acronym"`
	FullName       string `json:"full_name"`
	FirstName      string `json:"first_name"`
	LastName       string `json:"last_name"`
	DriverNumber   int    `json:"driver_number"`
	TeamName       string `json:"team_name"`
	TeamColour     string `json:"team_colour"`
	CountryCode    string `json:"country_code"`
	HeadshotURL    string `json:"headshot_url"`
}

type Lap struct {
	Date         time.Time `json:"date"`
	DriverKey    int       `json:"driver_key"`
	DriverNumber int       `json:"driver_number"`
	DurationS    *float64  `json:"duration_s"`
	IsPitOutLap  bool      `json:"is_pit_out_lap"`
	LapDuration  *float64  `json:"lap_duration"`
	LapNumber    int       `json:"lap_number"`
	MeetingKey   int       `json:"meeting_key"`
	SessionKey   int       `json:"session_key"`
	Seg1Time     *float64  `json:"seg1_time"`
	Seg2Time     *float64  `json:"seg2_time"`
	Seg3Time     *float64  `json:"seg3_time"`
	Seg1Medium   *int      `json:"seg1_medium"`
	Seg2Medium   *int      `json:"seg2_medium"`
	Seg3Medium   *int      `json:"seg3_medium"`
	I1Speed      *float64  `json:"i1_speed"`
	I2Speed      *float64  `json:"i2_speed"`
	Stint        int       `json:"stint"`
}

type Position struct {
	Date         time.Time `json:"date"`
	DriverKey    int       `json:"driver_key"`
	DriverNumber int       `json:"driver_number"`
	MeetingKey   int       `json:"meeting_key"`
	Position     int       `json:"position"`
	SessionKey   int       `json:"session_key"`
}

type Interval struct {
	Date         time.Time `json:"date"`
	DriverKey    int       `json:"driver_key"`
	DriverNumber int       `json:"driver_number"`
	MeetingKey   int       `json:"meeting_key"`
	Interval     *float64  `json:"interval"`
	IntervalType string    `json:"interval_type"`
	GapToFront   *float64  `json:"gap_to_front"`
	SessionKey   int       `json:"session_key"`
}

type Pit struct {
	Date         time.Time `json:"date"`
	DriverKey    int       `json:"driver_key"`
	DriverNumber int       `json:"driver_number"`
	Duration     *float64  `json:"duration"`
	LapNumber    int       `json:"lap_number"`
	MeetingKey   int       `json:"meeting_key"`
	PitDuration  *float64  `json:"pit_duration"`
	SessionKey   int       `json:"session_key"`
	Team         string    `json:"team"`
}

type Stint struct {
	Compound     string `json:"compound"`
	DriverKey    int    `json:"driver_key"`
	DriverNumber int    `json:"driver_number"`
	LapEnd       int    `json:"lap_end"`
	LapStart     int    `json:"lap_start"`
	MeetingKey   int    `json:"meeting_key"`
	SessionKey   int    `json:"session_key"`
	Stint        int    `json:"stint"`
	TyresAge     int    `json:"tyre_age_at_start"`
	TotalLaps    int    `json:"total_laps"`
}

type CarData struct {
	Date         time.Time `json:"date"`
	DriverKey    int       `json:"driver_key"`
	DriverNumber int       `json:"driver_number"`
	MeetingKey   int       `json:"meeting_key"`
	RPM          *int      `json:"rpm"`
	Speed        *float64  `json:"speed"`
	Throttle     *float64  `json:"throttle"`
	Brake        *float64  `json:"brake"`
	DRS          *int      `json:"drs"`
	SessionKey   int       `json:"session_key"`
	Gear         *int      `json:"gear"`
}

type Weather struct {
	AirTemp          *float64  `json:"air_temperature"`
	CircuitKey       int       `json:"circuit_key"`
	CircuitShortName string    `json:"circuit_short_name"`
	Humidity         *float64  `json:"humidity"`
	MeetingKey       int       `json:"meeting_key"`
	Pressure         *float64  `json:"pressure"`
	Rainfall         bool      `json:"rainfall"`
	SessionKey       int       `json:"session_key"`
	TrackTemp        *float64  `json:"track_temperature"`
	WindDirection    *float64  `json:"wind_direction"`
	WindSpeed        *float64  `json:"wind_speed"`
	Date             time.Time `json:"date"`
}

type Location struct {
	Date       time.Time `json:"date"`
	DriverKey  int       `json:"driver_key"`
	DriverNumber int     `json:"driver_number"`
	MeetingKey int       `json:"meeting_key"`
	SessionKey int       `json:"session_key"`
	X          *float64  `json:"x"`
	Y          *float64  `json:"y"`
	Z          *float64  `json:"z"`
}

type TeamRadio struct {
	Date         time.Time `json:"date"`
	DriverKey    int       `json:"driver_key"`
	DriverNumber int       `json:"driver_number"`
	MeetingKey   int       `json:"meeting_key"`
	RecordingURL string    `json:"recording_url"`
	SessionKey   int       `json:"session_key"`
	Team         string    `json:"team"`
}

type RaceControl struct {
	Category    string    `json:"category"`
	Date        time.Time `json:"date"`
	DriverKey   *int      `json:"driver_key"`
	Flag        string    `json:"flag"`
	LapNumber   *int      `json:"lap_number"`
	MeetingKey  int       `json:"meeting_key"`
	Message     string    `json:"message"`
	Scope       string    `json:"scope"`
	Sector      *int      `json:"sector"`
	SessionKey  int       `json:"session_key"`
}

type Overtake struct {
	Date         time.Time `json:"date"`
	DriverKey    int       `json:"driver_key"`
	DriverNumber int       `json:"driver_number"`
	MeetingKey   int       `json:"meeting_key"`
	SessionKey   int       `json:"session_key"`
}
