package main

import (
	"bazil.org/fuse"
	"bazil.org/fuse/fs"
	_ "bazil.org/fuse/fs/fstestutil"
	"bsfs/bookstack"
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

var api *bookstack.Api
var booksById map[uint64]*bookstack.Book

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

	api = bookstack.NewApi(
		"https://bookstack.local/bookstack",
		"lgExMLtBMmkJp9EA3iP7SZpCWfpl2mNF",
		"z0ERxcTSzB1o4n8vlz4jF1cDFpD5sNAH",
	)
	booksById = make(map[uint64]*bookstack.Book)

	err = fs.Serve(c, FS{})
	if err != nil {
		log.Fatal(err)
	}
}

// FS implements the hello world file system.
type FS struct {
}

//var rootDirEntries = map[string]fs.Node{
//	"README.txt": &File{
//		name:    "README.txt",
//		content: []byte("This is the root directory of our simple filesystem.\n"),
//	},
//	"hello.txt": &File{
//		name:    "hello.txt",
//		content: []byte("Hello, FUSE filesystem in Go!\n"),
//	},
//	"docs": &Dir{
//		name: "docs",
//		entries: map[string]fs.Node{
//			"guide.txt": &File{
//				name:    "guide.txt",
//				content: []byte("This is a guide to using our simple filesystem.\n"),
//			},
//			"tutorial.txt": &File{
//				name:    "tutorial.txt",
//				content: []byte("Tutorial: How to navigate and read files.\n"),
//			},
//		},
//	},
//	"config": &Dir{
//		name: "config",
//		entries: map[string]fs.Node{
//			"settings.txt": &File{
//				name:    "settings.txt",
//				content: []byte("default_mode=read-only\nversion=1.0\n"),
//			},
//		},
//	},
//}

func (FS) Root() (fs.Node, error) {

	books, err := bookstack.GetBooks(api)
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
		if _, ok := booksById[d.entityId]; !ok {
			book, err := bookstack.GetBookDetails(api, d.entityId)
			if err != nil {
				return nil, err
			}
			booksById[d.entityId] = book
		}

		// Copy book children to entries
		d.entries = make(map[string]fs.Node)
		for _, child := range booksById[d.entityId].Contents {
			if child.Type == "chapter" {
				d.entries[child.Slug] = &Dir{
					name:       child.Slug,
					entityType: "chapter",
					entityId:   child.Id,
					entries:    make(map[string]fs.Node),
				}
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
	name    string
	content []byte
}

func (f *File) Attr(ctx context.Context, a *fuse.Attr) error {
	a.Mode = 0444 // Read-only file
	a.Size = uint64(len(f.content))
	return nil
}

func (f *File) ReadAll(ctx context.Context) ([]byte, error) {
	return f.content, nil
}
