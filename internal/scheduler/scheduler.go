package scheduler

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/edsuwarna/f1-data-ingestion/internal/config"
	internal_sync "github.com/edsuwarna/f1-data-ingestion/internal/sync"
)

type Scheduler struct {
	syncer *internal_sync.Syncer
	cfg    *config.Config

	mu       sync.Mutex
	running  bool
	lastRun  time.Time
	lastErr  string
	nextMode string
}

func New(syncer *internal_sync.Syncer, cfg *config.Config) *Scheduler {
	return &Scheduler{syncer: syncer, cfg: cfg}
}

func (s *Scheduler) Run(ctx context.Context) {
	log.Println("[SCHED] Starting daemon loop")
	s.syncer.LogActivity(ctx, "info", "▶ Scheduler daemon started")

	// Run initial sync on startup
	s.runCycle(ctx)

	ticker := time.NewTicker(s.cfg.PollIdle)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("[SCHED] Stopping")
			return
		case <-ticker.C:
			s.runCycle(ctx)

			// Check if race weekend -> speed up polling
			if s.isRaceWeekend() {
				ticker.Reset(s.cfg.PollActive)
				s.nextMode = fmt.Sprintf("race (%v)", s.cfg.PollActive)
				log.Printf("[SCHED] Race weekend detected — polling every %v", s.cfg.PollActive)
			} else {
				ticker.Reset(s.cfg.PollIdle)
				s.nextMode = fmt.Sprintf("idle (%v)", s.cfg.PollIdle)
			}
		}
	}
}

// runCycle: sync dengan lock — skip kalo cycle sebelumnya masih jalan
func (s *Scheduler) runCycle(ctx context.Context) {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		log.Println("[SCHED] Cycle already running — skipping")
		return
	}
	s.running = true
	s.mu.Unlock()

	log.Println("[SCHED] Sync cycle starting")
	start := time.Now()

	err := s.syncer.SyncMeetings(ctx, s.cfg.SyncYear)
	if err != nil {
		s.lastErr = err.Error()
		log.Printf("[SCHED] Cycle error: %v", err)
	} else {
		s.lastErr = ""
	}

	s.mu.Lock()
	s.running = false
	s.lastRun = time.Now()
	s.mu.Unlock()

	log.Printf("[SCHED] Cycle finished in %v", time.Since(start).Round(time.Second))
}

func (s *Scheduler) isRaceWeekend() bool {
	// Simple heuristic: Thursday-Sunday = race weekend window
	now := time.Now()
	weekday := now.Weekday()
	return weekday >= time.Thursday && weekday <= time.Sunday
}

func (s *Scheduler) NextCheckIn() string {
	if s.isRaceWeekend() {
		return fmt.Sprintf("%v", s.cfg.PollActive)
	}
	return fmt.Sprintf("%v", s.cfg.PollIdle)
}

// Status: buat dashboard
func (s *Scheduler) Status() map[string]interface{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	status := "idle"
	if s.running {
		status = "syncing"
	}
	return map[string]interface{}{
		"status":    status,
		"last_run":  s.lastRun,
		"last_error": s.lastErr,
		"next_mode": s.nextMode,
	}
}
