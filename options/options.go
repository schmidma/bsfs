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

func ReadOptions() Options {
	opts, err := parseOptions(flag.CommandLine, os.Args[1:])
	if err != nil {
		os.Exit(2)
	}
	return opts
}

func parseOptions(flags *flag.FlagSet, args []string) (Options, error) {
	var opts Options
	flags.StringVar(&opts.Format, "format", "txt", "page file format [txt/html/pdf/md]")
	flags.StringVar(&opts.ApiBaseUrl, "base-url", os.Getenv("BS_URL"), "BookStack base url")
	flags.StringVar(&opts.ApiTokenId, "api-token-id", "", "BookStack API token ID (defaults to BS_TOKEN_ID)")
	flags.StringVar(&opts.ApiTokenSecret, "api-token-secret", "", "BookStack API token secret (defaults to BS_TOKEN_SECRET)")

	// Register empty defaults for help, then let explicit flags override the environment.
	opts.ApiTokenId = os.Getenv("BS_TOKEN_ID")
	opts.ApiTokenSecret = os.Getenv("BS_TOKEN_SECRET")

	flags.Usage = func() {
		fmt.Fprintf(flags.Output(), "Usage of %s:\n", flags.Name())
		fmt.Fprintf(flags.Output(), "  %s MOUNTPOINT\n", flags.Name())
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return Options{}, err
	}
	if flags.NArg() != 1 {
		flags.Usage()
		return Options{}, fmt.Errorf("expected one mount point")
	}
	opts.MountPoint = flags.Arg(0)
	return opts, nil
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
