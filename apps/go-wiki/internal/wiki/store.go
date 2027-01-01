// Package wiki storage: interface and default (file) implementation.
// Use InitStore to switch to PostgreSQL when DATABASE_URL is set.

package wiki

import "context"

// Store is the persistence backend for pages.
// Context is used for tracing and cancellation.
type Store interface {
	LoadPage(ctx context.Context, title string) (*Page, error)
	Save(ctx context.Context, p *Page) error
	ListPages(ctx context.Context) ([]string, error)
}

// store is the active backend; default is file store.
var store Store = &fileStore{}

// InitStore sets the storage backend. Call from main before RegisterRoutes.
// If DATABASE_URL is set, use NewPostgresStore; otherwise use default file store.
func InitStore(s Store) {
	store = s
}

// Health checks the active store. PostgreSQL must answer a ping.
func Health(ctx context.Context) error {
	if p, ok := store.(*PostgresStore); ok {
		return p.Ping(ctx)
	}
	return nil
}
