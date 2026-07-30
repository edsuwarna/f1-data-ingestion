package scheduler

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/edsuwarna/f1-data-ingestion/internal/config"
	"github.com/edsuwarna/f1-data-ingestion/internal/sync"
)

type Scheduler struct {
	syncer *sync.Syncer
	cfg    *config.Config
}

func New(syncer *sync.Syncer, cfg *config.Config) *Scheduler {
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
				log.Printf("[SCHED] Race weekend detected — polling every %v", s.cfg.PollActive)
			} else {
				ticker.Reset(s.cfg.PollIdle)
			}
		}
	}
}

func (s *Scheduler) runCycle(ctx context.Context) {
	log.Println("[SCHED] Sync cycle starting")
	if err := s.syncer.SyncMeetings(ctx, s.cfg.SyncYear); err != nil {
		log.Printf("[SCHED] Cycle error: %v", err)
	}
}

func (s *Scheduler) isRaceWeekend() bool {
	// Simple heuristic: Friday-Sunday check based on current day
	// Race weekends are typically Friday through Sunday
	now := time.Now()
	weekday := now.Weekday()

	// Most race weekends: Thursday (practice) through Sunday (race)
	// Some start Friday. We check a 4-day window.
	if weekday >= time.Thursday && weekday <= time.Sunday {
		return true
	}
	return false
}

func (s *Scheduler) NextCheckIn() string {
	if s.isRaceWeekend() {
		return fmt.Sprintf("%v", s.cfg.PollActive)
	}
	return fmt.Sprintf("%v", s.cfg.PollIdle)
}
