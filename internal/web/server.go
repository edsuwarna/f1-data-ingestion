package web

import (
	"context"
	"net/http"

	"github.com/edsuwarna/f1-data-ingestion/internal/config"
	"github.com/edsuwarna/f1-data-ingestion/internal/db"
	"github.com/edsuwarna/f1-data-ingestion/internal/scheduler"
	"github.com/edsuwarna/f1-data-ingestion/internal/sync"
)

type Server struct {
	cfg   *config.Config
	tsdb  *db.TimescaleStore
	sqlite *db.SQLiteStore
	syncer *sync.Syncer
	sched *scheduler.Scheduler
	mux   *http.ServeMux
}

func New(cfg *config.Config, tsdb *db.TimescaleStore, sqlite *db.SQLiteStore, syncer *sync.Syncer, sched *scheduler.Scheduler) *Server {
	return &Server{
		cfg: cfg, tsdb: tsdb, sqlite: sqlite,
		syncer: syncer, sched: sched, mux: http.NewServeMux(),
	}
}

func (s *Server) Start(ctx context.Context) error {
	// TODO: implement
	<-ctx.Done()
	return nil
}
