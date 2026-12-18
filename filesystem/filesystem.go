package filesystem

import (
	"context"
	"os"
	"sync"
	"sync/atomic"

	"bazil.org/fuse"
	fusefs "bazil.org/fuse/fs"

	"github.com/schmidma/bsfs/bookstack"
)

type BookStackFS struct {
	client *bookstack.Client
	format string
}

type directoryEntries map[string]fusefs.Node

type Directory struct {
	// Only book directories need to fetch their contents.
	fs     *BookStackFS
	bookID uint64

	mu      sync.Mutex
	loading *bookLoad
	entries directoryEntries // Immutable once published.
}

type PageFile struct {
	pageID uint64
	fs     *BookStackFS
	size   atomic.Uint64
}

func New(client *bookstack.Client, format string) *BookStackFS {
	return &BookStackFS{client: client, format: format}
}

func (fs *BookStackFS) Root() (fusefs.Node, error) {
	// FUSE calls Root at startup, before there is a request context.
	books, err := fs.client.AllBooks(context.Background())
	if err != nil {
		return nil, err
	}

	entries := make(directoryEntries, len(books))
	for _, book := range books {
		entries[book.Slug] = &Directory{fs: fs, bookID: book.ID}
	}
	return &Directory{entries: entries}, nil
}

func (dir *Directory) Attr(ctx context.Context, attr *fuse.Attr) error {
	attr.Mode = os.ModeDir | 0555 // Read-only directory
	return nil
}

func (dir *Directory) Lookup(ctx context.Context, name string) (fusefs.Node, error) {
	entries, err := dir.contents(ctx)
	if err != nil {
		return nil, err
	}
	node, ok := entries[name]
	if !ok {
		return nil, fuse.ENOENT
	}
	return node, nil
}

func (dir *Directory) ReadDirAll(ctx context.Context) ([]fuse.Dirent, error) {
	entries, err := dir.contents(ctx)
	if err != nil {
		return nil, err
	}
	dirents := make([]fuse.Dirent, 0, len(entries))
	for name, node := range entries {
		var direntType fuse.DirentType
		switch node.(type) {
		case *Directory:
			direntType = fuse.DT_Dir
		case *PageFile:
			direntType = fuse.DT_File
		}
		dirents = append(dirents, fuse.Dirent{Name: name, Type: direntType})
	}

	return dirents, nil
}

func (page *PageFile) Attr(ctx context.Context, attr *fuse.Attr) error {
	attr.Mode = 0444 // Read-only file
	attr.Size = page.size.Load()
	return nil
}

func (page *PageFile) ReadAll(ctx context.Context) ([]byte, error) {
	content, err := page.fs.client.PageExport(ctx, page.pageID, page.fs.format)
	if err != nil {
		return nil, err
	}
	page.size.Store(uint64(len(content)))
	return content, nil
}
