package main

import (
	"bazil.org/fuse"
	"bazil.org/fuse/fs"
	_ "bazil.org/fuse/fs/fstestutil"
	"bsfs/bookstack"
	"bsfs/loader"
	"context"
	"flag"
	"fmt"
	"log"
	"os"
)

func usage() {
	fmt.Fprintf(os.Stderr, "Usage of %s:\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s MOUNTPOINT\n", os.Args[0])
	flag.PrintDefaults()
}

var cachedLoader *loader.BookStackCachedLoader

func main() {
	flag.Usage = usage
	flag.Parse()

	if flag.NArg() != 1 {
		usage()
		os.Exit(2)
	}
	mountpoint := flag.Arg(0)

	c, err := fuse.Mount(
		mountpoint,
		fuse.FSName("bookstack"),
		fuse.Subtype("bookstack"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()

	api := bookstack.NewApi(
		"https://bookstack.local/bookstack",
		"lgExMLtBMmkJp9EA3iP7SZpCWfpl2mNF",
		"z0ERxcTSzB1o4n8vlz4jF1cDFpD5sNAH",
	)
	cachedLoader = loader.NewBookStackLoader(api)

	err = fs.Serve(c, FS{})
	if err != nil {
		log.Fatal(err)
	}
}

// FS implements the hello world file system.
type FS struct {
}

func (FS) Root() (fs.Node, error) {

	books, err := cachedLoader.AllBooks()
	if err != nil {
		return nil, err
	}

	dir := &Dir{
		name:       "",
		entries:    make(map[string]fs.Node),
		entityType: "",
		entityId:   0,
	}

	for _, book := range books {
		name := fmt.Sprintf("%s #%d", book.Name, book.Id)
		dir.entries[name] = &Dir{
			name:       name,
			entries:    make(map[string]fs.Node),
			entityType: "book",
			entityId:   book.Id,
		}
	}

	return dir, nil
}

type Dir struct {
	name       string
	entityType string
	entityId   uint64
	entries    map[string]fs.Node
}

func (d *Dir) Attr(ctx context.Context, a *fuse.Attr) error {
	a.Mode = os.ModeDir | 0555 // Read-only directory
	return nil
}

func (d *Dir) Lookup(ctx context.Context, name string) (fs.Node, error) {
	node, ok := d.entries[name]
	if !ok {
		return nil, fuse.ENOENT
	}
	return node, nil
}

func (d *Dir) ReadDirAll(ctx context.Context) ([]fuse.Dirent, error) {
	var dirents []fuse.Dirent

	if d.entityType == "book" {
		book, err := cachedLoader.Book(d.entityId)
		if err != nil {
			return nil, err
		}

		// Copy book children to entries
		d.entries = make(map[string]fs.Node)
		for _, child := range book.Contents {
			if child.Type == "chapter" {
				d.entries[child.Slug] = &Dir{
					name:       child.Slug,
					entityType: "chapter",
					entityId:   child.Id,
					entries:    make(map[string]fs.Node),
				}
			} else if child.Type == "page" {
				d.entries[child.Slug] = &File{
					name:   child.Slug,
					pageId: child.Id,
				}
			}
		}
	}

	if d.entityType == "chapter" {
		chapter, err := cachedLoader.Chapter(d.entityId)
		if err != nil {
			return nil, err
		}

		// Copy book children to entries
		d.entries = make(map[string]fs.Node)
		for _, child := range chapter.Pages {
			d.entries[child.Slug] = &File{
				name:   child.Slug,
				pageId: child.Id,
			}
		}
	}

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

type File struct {
	name   string
	pageId uint64
}

func (f *File) Attr(ctx context.Context, a *fuse.Attr) error {
	a.Mode = 0444     // Read-only file
	a.Size = 10000000 // Rough generic size since we can't know without fetching
	// TODO - Check if size limits response
	return nil
}

func (f *File) ReadAll(ctx context.Context) ([]byte, error) {
	return cachedLoader.PageContent(f.pageId, "plaintext")
}
