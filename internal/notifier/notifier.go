package notifier

import "github.com/edsuwarna/f1-data-ingestion/internal/db"

type Notifier struct {
	sqlite *db.SQLiteStore
}

func New(sqlite *db.SQLiteStore) *Notifier {
	return &Notifier{sqlite: sqlite}
}

func (n *Notifier) Send(format string, args ...interface{}) {
	// TODO: implement
}
