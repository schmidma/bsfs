package filesystem

import (
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"

	"bazil.org/fuse"

	"github.com/schmidma/bsfs/bookstack"
)

const bookWithChapter = `{"contents":[
	{"type":"page","id":3,"slug":"intro"},
	{"type":"chapter","id":4,"slug":"setup","pages":[{"id":5,"slug":"install"}]}
]}`

func testRoot(t *testing.T, mux *http.ServeMux) *Directory {
	t.Helper()
	mux.HandleFunc("GET /api/books", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"total":2,"data":[{"id":1,"slug":"first"},{"id":2,"slug":"second"}]}`)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	client := bookstack.NewClient(server.URL, "id", "secret")
	root, err := New(client, "md").Root()
	if err != nil {
		t.Fatal(err)
	}
	return root.(*Directory)
}

func lookupDir(t *testing.T, parent *Directory, name string) *Directory {
	t.Helper()
	node, err := parent.Lookup(t.Context(), name)
	if err != nil {
		t.Fatal(err)
	}
	return node.(*Directory)
}

func checkListing(t *testing.T, dir *Directory, want map[string]fuse.DirentType) {
	t.Helper()
	entries, err := dir.ReadDirAll(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	got := make(map[string]fuse.DirentType)
	for _, entry := range entries {
		got[entry.Name] = entry.Type
	}
	if len(entries) != len(want) || !maps.Equal(got, want) {
		t.Fatalf("directory entries: got %v, want %v", entries, want)
	}
	for name, kind := range want {
		node, err := dir.Lookup(t.Context(), name)
		if err != nil {
			t.Fatalf("lookup of listed entry %q: %v", name, err)
		}
		var attr fuse.Attr
		if err := node.Attr(t.Context(), &attr); err != nil {
			t.Fatalf("attributes for %q: %v", name, err)
		}
		mode := os.FileMode(0444)
		if kind == fuse.DT_Dir {
			mode = os.ModeDir | 0555
		}
		if attr.Mode != mode {
			t.Errorf("mode for %q: got %v, want %v", name, attr.Mode, mode)
		}
	}
}

func TestReadOnlyTree(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/books/1", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, bookWithChapter)
	})
	mux.HandleFunc("GET /api/books/2", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"contents":[]}`)
	})
	root := testRoot(t, mux)
	checkListing(t, root, map[string]fuse.DirentType{"first": fuse.DT_Dir, "second": fuse.DT_Dir})
	book := lookupDir(t, root, "first")
	checkListing(t, book, map[string]fuse.DirentType{"intro.md": fuse.DT_File, "setup": fuse.DT_Dir})
	chapter := lookupDir(t, book, "setup")
	checkListing(t, chapter, map[string]fuse.DirentType{"install.md": fuse.DT_File})
	checkListing(t, lookupDir(t, root, "second"), nil)

	if node, err := book.Lookup(t.Context(), "install.md"); node != nil || err != fuse.ENOENT {
		t.Fatalf("chapter page at book level: got %v, %v; want ENOENT", node, err)
	}
}

func TestBookLoadFailureIsNotAMissingEntry(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/books/1", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	})
	book := lookupDir(t, testRoot(t, mux), "first")
	if node, err := book.Lookup(t.Context(), "intro.md"); node != nil || err == nil || err == fuse.ENOENT {
		t.Fatalf("expected a book load error, got %v, %v", node, err)
	}
}

func TestPageReadRecoversAfterExportFailure(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/books/1", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, bookWithChapter)
	})
	var requests atomic.Int32
	mux.HandleFunc("GET /api/pages/3/export/markdown", func(w http.ResponseWriter, r *http.Request) {
		switch requests.Add(1) {
		case 1:
			io.WriteString(w, "# Intro")
		case 2:
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
		default:
			io.WriteString(w, "# Updated intro")
		}
	})
	book := lookupDir(t, testRoot(t, mux), "first")
	ctx := t.Context()
	node, err := book.Lookup(ctx, "intro.md")
	if err != nil {
		t.Fatal(err)
	}
	page := node.(*PageFile)
	first, err := page.ReadAll(ctx)
	if err != nil || string(first) != "# Intro" {
		t.Fatalf("initial read: %q, %v", first, err)
	}
	if data, err := page.ReadAll(ctx); err == nil || len(data) != 0 {
		t.Fatalf("failed export returned %q, %v", data, err)
	}
	var attr fuse.Attr
	if err := page.Attr(ctx, &attr); err != nil || attr.Size != uint64(len(first)) {
		t.Fatalf("size after failed export: %d, %v", attr.Size, err)
	}
	if data, err := page.ReadAll(ctx); err != nil || string(data) != "# Updated intro" {
		t.Fatalf("retry: %q, %v", data, err)
	}
}
