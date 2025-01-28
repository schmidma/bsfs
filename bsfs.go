package main

import (
	"bsfs/bookstack"
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"syscall"

	"bazil.org/fuse"
	"bazil.org/fuse/fs"
	_ "bazil.org/fuse/fs/fstestutil"
)

func usage() {
	fmt.Fprintf(os.Stderr, "Usage of %s:\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s MOUNTPOINT\n", os.Args[0])
	flag.PrintDefaults()
}

var api *bookstack.Api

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

	err = fs.Serve(c, FS{})
	if err != nil {
		log.Fatal(err)
	}
}

// FS implements the hello world file system.
type FS struct {
}

func (FS) Root() (fs.Node, error) {
	return Dir{
		path:  "",
		inode: 4000,
	}, nil
}

// Dir implements both Node and Handle for the root directory.
type Dir struct {
	path  string
	inode uint64
}

func (d Dir) Attr(ctx context.Context, a *fuse.Attr) error {
	a.Inode = d.inode
	a.Mode = os.ModeDir | 0o555
	return nil
}

func (Dir) Lookup(ctx context.Context, name string) (fs.Node, error) {
	if name == "hello" || name == "beans" {
		return File{name: name}, nil
	}
	return nil, syscall.ENOENT
}

var dirDirs = []fuse.Dirent{
	{Inode: 2000, Name: "hello", Type: fuse.DT_File},
	{Inode: 3000, Name: "beans", Type: fuse.DT_File},
}

func (d Dir) ReadDirAll(ctx context.Context) ([]fuse.Dirent, error) {
	var results []fuse.Dirent

	fmt.Println(d.path)
	if d.path == "" {
		books, err := bookstack.GetBooks(api)
		if err != nil {
			fmt.Println(err)
			return nil, err
		}

		for _, book := range books {
			results = append(results, fuse.Dirent{
				Inode: book.Id,
				Name:  book.Slug,
				Type:  fuse.DT_Dir,
			})
		}

		return results, nil
	}

	return dirDirs, nil
}

// File implements both Node and Handle for the hello file.
type File struct {
	name string
}

const greeting = "hello, world\n"

func (File) Attr(ctx context.Context, a *fuse.Attr) error {
	a.Inode = 2000
	a.Mode = 0o444
	a.Size = uint64(len(greeting))
	return nil
}

func (f File) ReadAll(ctx context.Context) ([]byte, error) {
	if f.name == "beans" {
		return []byte("You're a bean toad"), nil
	}
	return []byte(greeting), nil
}
