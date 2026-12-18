package filesystem

import (
	"context"
	"os"

	"bazil.org/fuse"
	"bazil.org/fuse/fs"

	"github.com/schmidma/bsfs/bookstack"
	"github.com/schmidma/bsfs/options"
)

type FS struct {
	loader  *bookstack.CachedLoader
	options options.Options
}

type Dir struct {
	name       string
	entityType string
	entityId   uint64
	entries    map[string]fs.Node
	fs         *FS
}

type File struct {
	name   string
	pageId uint64
	fs     *FS
	size   uint64
}

func NewFilesystem(loader *bookstack.CachedLoader, options options.Options) *FS {
	return &FS{
		loader:  loader,
		options: options,
	}
}

func (f *FS) Root() (fs.Node, error) {

	books, err := f.loader.AllBooks()
	if err != nil {
		return nil, err
	}

	dir := &Dir{
		name:       "",
		entries:    make(map[string]fs.Node),
		entityType: "",
		entityId:   0,
		fs:         f,
	}

	for _, book := range books {
		bookDir := bookToDirectory(book, f)
		dir.entries[bookDir.name] = bookDir
	}

	return dir, nil
}

func (d *Dir) Attr(ctx context.Context, a *fuse.Attr) error {
	a.Mode = os.ModeDir | 0555 // Read-only directory
	return nil
}

func (d *Dir) Lookup(ctx context.Context, name string) (fs.Node, error) {
	if d.entries == nil {
		err := loadDirectoryContents(d)
		if err != nil {
			return nil, err
		}
	}

	node, ok := d.entries[name]
	if !ok {
		return nil, fuse.ENOENT
	}
	return node, nil
}

func (d *Dir) ReadDirAll(ctx context.Context) ([]fuse.Dirent, error) {

	if d.entries == nil {
		err := loadDirectoryContents(d)
		if err != nil {
			return nil, err
		}
	}

	var dirents []fuse.Dirent

	for name, node := range d.entries {
		var direntType fuse.DirentType
		switch node.(type) {
		case *Dir:
			direntType = fuse.DT_Dir
		case *File:
			direntType = fuse.DT_File
		}
		dirents = append(dirents, fuse.Dirent{Name: name, Type: direntType})
	}

	return dirents, nil
}

func (f *File) Attr(ctx context.Context, a *fuse.Attr) error {
	a.Mode = 0444   // Read-only file
	a.Size = f.size // Rough generic size since we can't know without fetching
	// TODO - Check if size limits response
	return nil
}

func (f *File) ReadAll(ctx context.Context) ([]byte, error) {
	content, err := f.fs.loader.PageContent(f.pageId, f.fs.options.Format)
	f.size = uint64(len(content))
	return content, err
}
