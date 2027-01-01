// Package wiki provides the core wiki/form data model and persistence.
// https://go.dev/doc/articles/wiki/
package wiki

import (
	"context"
	"os"
	"path/filepath"
)

// Page represents a single wiki page (or form submission) in memory.
type Page struct {
	Title string
	Body  []byte
}

// Save persists the page using the active store (file or Postgres).
func (p *Page) Save(ctx context.Context) error {
	return store.Save(ctx, p)
}

// LoadPage loads a page by title from the active store.
func LoadPage(ctx context.Context, title string) (*Page, error) {
	return store.LoadPage(ctx, title)
}

// ListPages returns all page titles from the active store.
func ListPages(ctx context.Context) ([]string, error) {
	return store.ListPages(ctx)
}

// --- File store (default) ---

func dataDir() string {
	if d := os.Getenv("DATA_DIR"); d != "" {
		return d
	}
	return "."
}

type fileStore struct{}

func (f *fileStore) LoadPage(_ context.Context, title string) (*Page, error) {
	path := filepath.Join(dataDir(), title+".txt")
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return &Page{Title: title, Body: body}, nil
}

func (f *fileStore) Save(_ context.Context, p *Page) error {
	path := filepath.Join(dataDir(), p.Title+".txt")
	return os.WriteFile(path, p.Body, 0600)
}

func (f *fileStore) ListPages(_ context.Context) ([]string, error) {
	dir := dataDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var titles []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if len(name) > 4 && name[len(name)-4:] == ".txt" {
			titles = append(titles, name[:len(name)-4])
		}
	}
	return titles, nil
}
