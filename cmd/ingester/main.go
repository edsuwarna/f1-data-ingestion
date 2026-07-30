package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/edsuwarna/f1-data-ingestion/internal/config"
	"github.com/edsuwarna/f1-data-ingestion/internal/db"
	"github.com/edsuwarna/f1-data-ingestion/internal/fetcher"
	"github.com/edsuwarna/f1-data-ingestion/internal/notifier"
	"github.com/edsuwarna/f1-data-ingestion/internal/scheduler"
	"github.com/edsuwarna/f1-data-ingestion/internal/sync"
	"github.com/edsuwarna/f1-data-ingestion/internal/web"
)

func main() {
	cfg := config.Load()

	log.Println("=== F1 Ingester starting ===")

	// OpenF1 API client
	fetch := fetcher.New(cfg.OpenF1BaseURL, cfg.RequestDelay, cfg.WorkerPoolSize)

	// TimescaleDB
	tsdb, err := db.NewTimescale(cfg.DSN())
	if err != nil {
		log.Fatalf("TimescaleDB: %v", err)
	}
	defer tsdb.Close()

	// SQLite
	sldb, err := db.NewSQLite(cfg.SQLitePath)
	if err != nil {
		log.Fatalf("SQLite: %v", err)
	}
	defer sldb.Close()

	// Notifier
	notif := notifier.New(sldb)

	// Sync orchestrator
	syncer := sync.New(fetch, tsdb, sldb, notif)

	// Scheduler daemon
	sched := scheduler.New(syncer, cfg)

	// Web dashboard
	srv := web.New(cfg, tsdb, sldb, syncer, sched)

	// Context with cancel for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start scheduler in background
	go sched.Run(ctx)

	// Start web server in background
	go func() {
		if err := srv.Start(ctx); err != nil {
			log.Printf("Web server: %v", err)
			cancel()
		}
	}()

	fmt.Println()
	log.Println("✓ TimescaleDB connected")
	log.Println("✓ SQLite connected")
	log.Printf("✓ Web dashboard at :%s\n", cfg.Port)
	log.Printf("✓ Scheduler running (idle=%v, active=%v)", cfg.PollIdle, cfg.PollActive)
	log.Println("✓ Waiting for signals (Ctrl+C to stop)")
	fmt.Println()

	// Notify startup
	notif.Send("🟢 F1 Ingester started — season %d", cfg.SyncYear)

	// Wait for signal
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	log.Println("\nShutting down...")
	notif.Send("🔴 F1 Ingester stopping")
	cancel()
}
