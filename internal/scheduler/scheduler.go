package scheduler

import (
	"context"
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
	// TODO: implement
	<-ctx.Done()
}
