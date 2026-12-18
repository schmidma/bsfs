package filesystem

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"bazil.org/fuse"

	"github.com/schmidma/bsfs/bookstack"
)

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

func TestParallelBookAccess(t *testing.T) {
	var requests atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/books/1", func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		io.WriteString(w, `{"contents":[
			{"type":"page","id":3,"slug":"intro"},
			{"type":"chapter","id":4,"slug":"setup","pages":[{"id":5,"slug":"install"}]}
		]}`)
	})
	mux.HandleFunc("GET /api/pages/5/export/markdown", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "# Install")
	})
	book := lookupDir(t, testRoot(t, mux), "first")
	ctx := t.Context()
	var readers sync.WaitGroup
	for range 8 {
		readers.Go(func() {
			entries, err := book.ReadDirAll(ctx)
			if err != nil || len(entries) != 2 {
				t.Errorf("incomplete book: %v, %v", entries, err)
			}
		})
		readers.Go(func() {
			chapter, err := book.Lookup(ctx, "setup")
			if err != nil {
				t.Error(err)
				return
			}
			node, err := chapter.(*Directory).Lookup(ctx, "install.md")
			if err != nil {
				t.Error(err)
				return
			}
			page := node.(*PageFile)
			content, err := page.ReadAll(ctx)
			if err != nil || string(content) != "# Install" {
				t.Errorf("reading page: %q, %v", content, err)
			}
			var attr fuse.Attr
			if err := page.Attr(ctx, &attr); err != nil || attr.Size != uint64(len(content)) {
				t.Errorf("page size after read: %d, %v", attr.Size, err)
			}
		})
	}
	readers.Wait()
	if requests.Load() != 1 {
		t.Errorf("got %d requests for the same book, want 1", requests.Load())
	}
}

func TestBookLoadIsolation(t *testing.T) {
	started := make(chan struct{})
	var requests atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/books/1", func(w http.ResponseWriter, r *http.Request) {
		if requests.Add(1) == 1 {
			close(started)
			<-r.Context().Done()
			return
		}
		io.WriteString(w, `{"contents":[{"type":"page","id":7,"slug":"intro"}]}`)
	})
	mux.HandleFunc("GET /api/books/2", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"contents":[]}`)
	})
	root := testRoot(t, mux)
	first := lookupDir(t, root, "first")
	second := lookupDir(t, root, "second")
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	owner, interrupt := context.WithCancel(ctx)
	defer interrupt()
	result := make(chan error, 1)
	go func() {
		_, err := first.ReadDirAll(owner)
		result <- err
	}()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("first book request never arrived")
	}

	// Keep a lookup active while the original request is interrupted.
	lookup := make(chan error, 1)
	go func() {
		_, err := first.Lookup(ctx, "intro.md")
		lookup <- err
	}()
	if _, err := second.ReadDirAll(ctx); err != nil {
		t.Fatalf("unrelated book blocked: %v", err)
	}
	waiter, stop := context.WithCancel(ctx)
	stop()
	if _, err := first.Lookup(waiter, "intro.md"); err != context.Canceled {
		t.Fatalf("interrupted waiter got %v", err)
	}
	interrupt()
	if err := <-result; err != context.Canceled {
		t.Fatalf("interrupted listing got %v", err)
	}
	if err := <-lookup; err != nil {
		t.Fatalf("concurrent lookup failed after interrupt: %v", err)
	}
	if requests.Load() != 2 {
		t.Errorf("wanted one interrupted load and one retry, got %d requests", requests.Load())
	}
}

func TestIncompleteBookCanBeRetried(t *testing.T) {
	responses := []string{
		`{"contents":null}`,
		`{"contents":[null]}`,
		`{"contents":[{"type":"page","id":1,"slug":"intro"},{"type":"chapter","slug":"setup","pages":[null]}]}`,
		`{"contents":[{"type":"chapter","slug":"setup","pages":[]}]}`,
	}
	var requests atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/books/1", func(w http.ResponseWriter, r *http.Request) {
		index := int(requests.Add(1)) - 1
		if index >= len(responses) {
			t.Error("unexpected book request")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		io.WriteString(w, responses[index])
	})
	book := lookupDir(t, testRoot(t, mux), "first")
	for range len(responses) - 1 {
		if entries, err := book.ReadDirAll(t.Context()); err == nil || entries != nil {
			t.Fatalf("expected incomplete book to fail, got %v, %v", entries, err)
		}
	}
	lookupDir(t, book, "setup")
}
