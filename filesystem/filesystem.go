package filesystem

import (
	"context"
	"os"

	"bazil.org/fuse"
	fusefs "bazil.org/fuse/fs"

	"github.com/schmidma/bsfs/bookstack"
	"github.com/schmidma/bsfs/options"
)

type BookStackFS struct {
	loader  *bookstack.CachedLoader
	options options.Options
}

type Directory struct {
	name       string
	entityType string
	entityID   uint64
	entries    map[string]fusefs.Node
	fs         *BookStackFS
}

type PageFile struct {
	name   string
	pageID uint64
	fs     *BookStackFS
	size   uint64
}

func New(loader *bookstack.CachedLoader, opts options.Options) *BookStackFS {
	return &BookStackFS{
		loader:  loader,
		options: opts,
	}
}

func (fs *BookStackFS) Root() (fusefs.Node, error) {
	// FUSE calls Root at startup, before there is a request context.
	books, err := fs.loader.AllBooks(context.Background())
	if err != nil {
		return nil, err
	}

	root := &Directory{
		entries: make(map[string]fusefs.Node),
		fs:      fs,
	}
	for _, book := range books {
		bookDir := bookToDirectory(book, fs)
		root.entries[bookDir.name] = bookDir
	}

	return root, nil
}

func (dir *Directory) Attr(ctx context.Context, attr *fuse.Attr) error {
	attr.Mode = os.ModeDir | 0555 // Read-only directory
	return nil
}

func (dir *Directory) Lookup(ctx context.Context, name string) (fusefs.Node, error) {
	if dir.entries == nil {
		if err := loadDirectoryContents(ctx, dir); err != nil {
			return nil, err
		}
	}

	node, ok := dir.entries[name]
	if !ok {
		return nil, fuse.ENOENT
	}
	return node, nil
}

func (dir *Directory) ReadDirAll(ctx context.Context) ([]fuse.Dirent, error) {
	if dir.entries == nil {
		if err := loadDirectoryContents(ctx, dir); err != nil {
			return nil, err
		}
	}

	var dirents []fuse.Dirent

	for name, node := range dir.entries {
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
	attr.Size = page.size
	return nil
}

func (page *PageFile) ReadAll(ctx context.Context) ([]byte, error) {
	content, err := page.fs.loader.PageExport(ctx, page.pageID, page.fs.options.Format)
	if err != nil {
		return nil, err
	}
	page.size = uint64(len(content))
	return content, nil
}
