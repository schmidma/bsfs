package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"bazil.org/fuse"
	fusefs "bazil.org/fuse/fs"

	"github.com/schmidma/bsfs/bookstack"
	"github.com/schmidma/bsfs/filesystem"
	"github.com/schmidma/bsfs/options"
)

func main() {
	opts := options.Read()
	if err := options.Validate(opts); err != nil {
		println(err.Error())
		os.Exit(1)
	}

	conn, err := fuse.Mount(
		opts.MountPoint,
		fuse.FSName("bookstack"),
		fuse.Subtype("bookstack"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	client := bookstack.NewClient(opts.BaseURL, opts.TokenID, opts.TokenSecret)
	loader := bookstack.NewCachedLoader(client)

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-shutdown
		fuse.Unmount(opts.MountPoint)
		os.Exit(1)
	}()

	fmt.Printf("Mounted read-only filesystem at %s\n", opts.MountPoint)
	fmt.Println("Press Ctrl+C to unmount")
	err = fusefs.Serve(conn, filesystem.New(loader, opts))
	if err != nil {
		log.Fatal(err)
	}
}
