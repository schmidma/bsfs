package options

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

type Options struct {
	ApiBaseUrl     string
	ApiTokenId     string
	ApiTokenSecret string
	MountPoint     string
	Format         string
}

func usage() {
	fmt.Fprintf(os.Stderr, "Usage of %s:\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s MOUNTPOINT\n", os.Args[0])
	flag.PrintDefaults()
}

func ReadOptions() Options {
	formatPtr := flag.String("format", "txt", "page file format [txt/html/pdf/md]")
	bsApiBaseUrlPtr := flag.String("base-url", os.Getenv("BS_URL"), "BookStack base url")
	bsApiTokenId := flag.String("api-token-id", os.Getenv("BS_TOKEN_ID"), "BookStack api token id")
	bsApiTokenSecret := flag.String("api-token-secret", os.Getenv("BS_TOKEN_SECRET"), "BookStack api token secret")

	flag.Usage = usage
	flag.Parse()

	if flag.NArg() != 1 {
		usage()
		os.Exit(2)
	}

	mountPoint := flag.Arg(0)

	return Options{
		ApiBaseUrl:     *bsApiBaseUrlPtr,
		ApiTokenId:     *bsApiTokenId,
		ApiTokenSecret: *bsApiTokenSecret,
		MountPoint:     mountPoint,
		Format:         *formatPtr,
	}
}

func ValidateOptions(options Options) error {
	var errors []string

	if options.ApiBaseUrl == "" {
		errors = append(errors, "No BookStack base URL specified")
	}

	if options.ApiTokenId == "" {
		errors = append(errors, "No BookStack api token id specified")
	}

	if options.ApiTokenSecret == "" {
		errors = append(errors, "No BookStack api token secret specified")
	}

	f := options.Format
	if f != "txt" && f != "html" && f != "md" && f != "pdf" {
		errors = append(errors, "Unexpected format specified")
	}

	if len(errors) > 0 {
		return fmt.Errorf("%s", strings.Join(errors, "\n"))
	}

	return nil
}
