package main

import (
	"bazil.org/fuse"
	"bazil.org/fuse/fs"
	_ "bazil.org/fuse/fs/fstestutil"
	"bsfs/bookstack"
	"bsfs/filesystem"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
)

var cachedLoader *bookstack.CachedLoader

func main() {

	options := readOptions()
	errors := validateOptions(options)
	if errors != nil {
		println(errors.Error())
		os.Exit(1)
	}

	c, err := fuse.Mount(
		options.MountPoint,
		fuse.FSName("bookstack"),
		fuse.Subtype("bookstack"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()

	api := bookstack.NewApi(
		options.ApiBaseUrl,
		options.ApiTokenId,
		options.ApiTokenSecret,
	)
	cachedLoader = bookstack.NewBookStackLoader(api)

	// Handle SIGINT and SIGTERM
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sig
		fuse.Unmount(options.MountPoint)
		os.Exit(1)
	}()

	// Serve the filesystem
	fmt.Printf("Mounted read-only filesystem at %s\n", options.MountPoint)
	fmt.Println("Press Ctrl+C to unmount")
	if err := fs.Serve(c, filesystem.NewFilesystem(cachedLoader)); err != nil {
		log.Fatal(err)
	}
}
