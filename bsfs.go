package main

import (
	"bazil.org/fuse"
	"bazil.org/fuse/fs"
	_ "bazil.org/fuse/fs/fstestutil"
	"bsfs/bookstack"
	"bsfs/filesystem"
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

var cachedLoader *bookstack.BookStackCachedLoader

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

	cachedLoader = bookstack.NewBookStackLoader(api)
	err = fs.Serve(c, filesystem.NewFilesystem(cachedLoader))

	if err != nil {
		log.Fatal(err)
	}
}
