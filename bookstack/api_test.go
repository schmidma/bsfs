package bookstack

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func testClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return NewClient(server.URL+"/wiki/", "test-id", "test-secret")
}

func TestAllBooks(t *testing.T) {
	for _, tc := range []struct {
		name         string
		total, limit int
		offsets      []int
	}{
		{"empty", 0, 500, []int{0}},
		{"exact batch", 500, 500, []int{0}},
		{"multiple batches", 501, 500, []int{0, 500}},
		{"server caps count", 5, 2, []int{0, 2, 4}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests atomic.Int32
			client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/wiki/api/books" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL)
				}
				if r.Header.Get("Authorization") != "Token test-id:test-secret" {
					t.Error("missing or incorrect BookStack authorization")
				}
				query := r.URL.Query()
				if query.Get("sort") != "id" || query.Get("count") != "500" {
					t.Errorf("unexpected listing parameters: %s", r.URL)
				}
				index := int(requests.Add(1)) - 1
				offset, err := strconv.Atoi(query.Get("offset"))
				if err != nil || index >= len(tc.offsets) || offset != tc.offsets[index] {
					t.Errorf("unexpected request %d: %s", index+1, r.URL)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				books := []map[string]int{}
				for i := offset; i < min(offset+tc.limit, tc.total); i++ {
					books = append(books, map[string]int{"id": 2*i + 1})
				}
				json.NewEncoder(w).Encode(map[string]any{"total": tc.total, "data": books})
			})

			books, err := client.AllBooks(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if len(books) != tc.total {
				t.Fatalf("got %d books, want %d", len(books), tc.total)
			}
			for i, book := range books {
				if book.ID != uint64(2*i+1) || book.Type != "book" {
					t.Fatalf("unexpected book at offset %d: %+v", i, book)
				}
			}
		})
	}
}

func TestAllBooksRejectsIncompleteListings(t *testing.T) {
	const first = `{"total":2,"data":[{"id":1}]}`
	for name, batches := range map[string][]string{
		"missing total":      {`{"data":[]}`},
		"null total":         {`{"total":null,"data":[]}`},
		"empty batch":        {first, `{"total":2,"data":[]}`},
		"repeated batch":     {first, first},
		"changed total":      {first, `{"total":3,"data":[{"id":2},{"id":3}]}`},
		"malformed response": {first, `{"total":2,`},
	} {
		t.Run(name, func(t *testing.T) {
			var requests atomic.Int32
			client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				index := int(requests.Add(1)) - 1
				if index >= len(batches) {
					t.Error("continued after an invalid batch")
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				io.WriteString(w, batches[index])
			})
			if books, err := client.AllBooks(t.Context()); err == nil || books != nil {
				t.Fatalf("expected an error and no partial listing, got %v, %v", books, err)
			}
		})
	}
}

func TestPageExport(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s\x00\xff", r.URL.Path)
	})
	for format, endpoint := range map[string]string{"md": "markdown", "txt": "plaintext", "pdf": "pdf", "html": "html"} {
		data, err := client.PageExport(t.Context(), 17, format)
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != "/wiki/api/pages/17/export/"+endpoint+"\x00\xff" {
			t.Errorf("unexpected %s export: %q", format, data)
		}
	}
}

func TestBookHTTPError(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "private server details", http.StatusForbidden)
	})
	book, err := client.Book(t.Context(), 42)
	var status *HTTPError
	if book != nil || !errors.As(err, &status) || status.StatusCode != http.StatusForbidden || status.Path != "books/42" {
		t.Fatalf("expected a forbidden book request, got %v, %v", book, err)
	}
	if strings.Contains(err.Error(), "private server details") || strings.Contains(err.Error(), "test-secret") {
		t.Fatal("HTTP error exposed private data")
	}
}

func TestPageExportCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "partial export")
		w.(http.Flusher).Flush()
		cancel()
		select {
		case <-r.Context().Done():
		case <-time.After(5 * time.Second):
			t.Error("server did not observe cancellation")
		}
	})

	data, err := client.PageExport(ctx, 17, "md")
	if err != context.Canceled || data != nil {
		t.Fatalf("expected cancellation without partial data, got %q, %v", data, err)
	}
}
