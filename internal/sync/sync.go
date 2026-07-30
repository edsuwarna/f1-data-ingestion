package sync

import (
	"github.com/edsuwarna/f1-data-ingestion/internal/db"
	"github.com/edsuwarna/f1-data-ingestion/internal/fetcher"
	"github.com/edsuwarna/f1-data-ingestion/internal/notifier"
)

type Syncer struct {
	fetch   *fetcher.Client
	tsdb    *db.TimescaleStore
	sqlite  *db.SQLiteStore
	notif   *notifier.Notifier
}

func New(fetch *fetcher.Client, tsdb *db.TimescaleStore, sqlite *db.SQLiteStore, notif *notifier.Notifier) *Syncer {
	return &Syncer{fetch: fetch, tsdb: tsdb, sqlite: sqlite, notif: notif}
}
