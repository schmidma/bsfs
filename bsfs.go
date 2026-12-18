package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"bazil.org/fuse"
	"bazil.org/fuse/fs"
	_ "bazil.org/fuse/fs/fstestutil"

	"github.com/schmidma/bsfs/bookstack"
	"github.com/schmidma/bsfs/filesystem"
	"github.com/schmidma/bsfs/options"
)

var cachedLoader *bookstack.CachedLoader

func main() {

	opts := options.ReadOptions()
	errors := options.ValidateOptions(opts)
	if errors != nil {
		println(errors.Error())
		os.Exit(1)
	}

	c, err := fuse.Mount(
		opts.MountPoint,
		fuse.FSName("bookstack"),
		fuse.Subtype("bookstack"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()

	api := bookstack.NewApi(
		opts.ApiBaseUrl,
		opts.ApiTokenId,
		opts.ApiTokenSecret,
	)
	cachedLoader = bookstack.NewBookStackLoader(api)

	// Handle SIGINT and SIGTERM
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sig
		fuse.Unmount(opts.MountPoint)
		os.Exit(1)
	}()

	// Serve the filesystem
	fmt.Printf("Mounted read-only filesystem at %s\n", opts.MountPoint)
	fmt.Println("Press Ctrl+C to unmount")
	if err := fs.Serve(c, filesystem.NewFilesystem(cachedLoader, opts)); err != nil {
		log.Fatal(err)
	}
}
