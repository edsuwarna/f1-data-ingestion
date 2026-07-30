package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	OpenF1BaseURL string

	PollIdle   time.Duration
	PollActive time.Duration

	WorkerPoolSize int
	RequestDelay   time.Duration
	Port           string
	SyncYear       int

	SQLitePath       string
	DashboardUser    string
	DashboardPassBcrypt string
}

func Load() *Config {
	godotenv.Load()

	year, _ := strconv.Atoi(getEnv("SYNC_YEAR", "2026"))
	poolSize, _ := strconv.Atoi(getEnv("WORKER_POOL", "5"))
	delayMs, _ := strconv.Atoi(getEnv("REQUEST_DELAY_MS", "300"))

	return &Config{
		DBHost:        getEnv("DB_HOST", "localhost"),
		DBPort:        getEnv("DB_PORT", "5432"),
		DBUser:        getEnv("DB_USER", "n8n-workflow"),
		DBPassword:    getEnv("DB_PASSWORD", ""),
		DBName:        getEnv("DB_NAME", "formula1"),
		OpenF1BaseURL: getEnv("OPENF1_BASE_URL", "https://api.openf1.org/v1"),
		PollIdle:      durationFromEnv("POLL_IDLE_SEC", 1800),
		PollActive:    durationFromEnv("POLL_ACTIVE_SEC", 60),
		WorkerPoolSize: poolSize,
		RequestDelay:   time.Duration(delayMs) * time.Millisecond,
		Port:           getEnv("PORT", "8080"),
		SyncYear:       year,
		SQLitePath:     getEnv("SQLITE_PATH", "/data/ingester.db"),
		DashboardUser:  getEnv("DASHBOARD_USER", "f1admin"),
		DashboardPassBcrypt: getEnv("DASHBOARD_PASS_HASH", ""),
	}
}

func (c *Config) DSN() string {
	return "postgres://" + c.DBUser + ":" + c.DBPassword + "@" + c.DBHost + ":" + c.DBPort + "/" + c.DBName
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func durationFromEnv(key string, fallbackSec int) time.Duration {
	v, err := strconv.Atoi(getEnv(key, strconv.Itoa(fallbackSec)))
	if err != nil {
		return time.Duration(fallbackSec) * time.Second
	}
	return time.Duration(v) * time.Second
}
