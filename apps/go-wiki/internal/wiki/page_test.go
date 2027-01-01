package wiki

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestFileStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DATA_DIR", dir)

	ctx := context.Background()
	page := &Page{Title: "FrontPage", Body: []byte("hello")}
	if err := page.Save(ctx); err != nil {
		t.Fatal(err)
	}

	got, err := LoadPage(ctx, "FrontPage")
	if err != nil {
		t.Fatal(err)
	}
	if string(got.Body) != "hello" {
		t.Fatalf("body %q", got.Body)
	}

	titles, err := ListPages(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(titles) != 1 || titles[0] != "FrontPage" {
		t.Fatalf("titles %v", titles)
	}

	path := filepath.Join(dir, "FrontPage.txt")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("perm %o", info.Mode().Perm())
	}
}
