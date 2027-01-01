package wiki

import (
	"context"
	"database/sql"
	"errors"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

const schema = `
CREATE TABLE IF NOT EXISTS pages (
	title TEXT PRIMARY KEY,
	body  TEXT NOT NULL DEFAULT ''
);
`

type PostgresStore struct {
	db *sql.DB
}

// ConnectPostgres opens the database and waits until it answers or timeout elapses.
func ConnectPostgres(connStr string, timeout time.Duration) (*PostgresStore, error) {
	deadline := time.Now().Add(timeout)
	var last error
	for time.Now().Before(deadline) {
		store, err := NewPostgresStore(connStr)
		if err == nil {
			return store, nil
		}
		last = err
		time.Sleep(time.Second)
	}
	return nil, last
}

func NewPostgresStore(connStr string) (*PostgresStore, error) {
	db, err := sql.Open("pgx", connStr)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(2)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	return &PostgresStore{db: db}, nil
}

func (s *PostgresStore) Close() error {
	return s.db.Close()
}

func (s *PostgresStore) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

func (s *PostgresStore) LoadPage(ctx context.Context, title string) (*Page, error) {
	ctx, span := otel.Tracer("gowiki.store").Start(ctx, "db.LoadPage")
	defer span.End()
	span.SetAttributes(attribute.String("page.title", title))
	var body []byte
	err := s.db.QueryRowContext(ctx, "SELECT body FROM pages WHERE title = $1", title).Scan(&body)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		return nil, err
	}
	return &Page{Title: title, Body: body}, nil
}

func (s *PostgresStore) Save(ctx context.Context, p *Page) error {
	ctx, span := otel.Tracer("gowiki.store").Start(ctx, "db.Save")
	defer span.End()
	span.SetAttributes(attribute.String("page.title", p.Title))
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO pages (title, body) VALUES ($1, $2)
		 ON CONFLICT (title) DO UPDATE SET body = $2`,
		p.Title, p.Body,
	)
	return err
}

func (s *PostgresStore) ListPages(ctx context.Context) ([]string, error) {
	ctx, span := otel.Tracer("gowiki.store").Start(ctx, "db.ListPages")
	defer span.End()
	rows, err := s.db.QueryContext(ctx, "SELECT title FROM pages ORDER BY title")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var titles []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		titles = append(titles, t)
	}
	return titles, rows.Err()
}
