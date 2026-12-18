package options

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

type Options struct {
	BaseURL     string
	TokenID     string
	TokenSecret string
	MountPoint  string
	Format      string
}

func Read() Options {
	opts, err := parseOptions(flag.CommandLine, os.Args[1:])
	if err != nil {
		os.Exit(2)
	}
	return opts
}

func parseOptions(flags *flag.FlagSet, args []string) (Options, error) {
	var opts Options
	flags.StringVar(&opts.Format, "format", "txt", "page file format [txt/html/pdf/md]")
	flags.StringVar(&opts.BaseURL, "base-url", os.Getenv("BS_URL"), "BookStack base url")
	flags.StringVar(&opts.TokenID, "api-token-id", "", "BookStack API token ID (defaults to BS_TOKEN_ID)")
	flags.StringVar(&opts.TokenSecret, "api-token-secret", "", "BookStack API token secret (defaults to BS_TOKEN_SECRET)")

	// Register empty defaults for help, then let explicit flags override the environment.
	opts.TokenID = os.Getenv("BS_TOKEN_ID")
	opts.TokenSecret = os.Getenv("BS_TOKEN_SECRET")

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

func Validate(opts Options) error {
	var problems []string

	if opts.BaseURL == "" {
		problems = append(problems, "No BookStack base URL specified")
	}

	if opts.TokenID == "" {
		problems = append(problems, "No BookStack api token id specified")
	}

	if opts.TokenSecret == "" {
		problems = append(problems, "No BookStack api token secret specified")
	}

	format := opts.Format
	if format != "txt" && format != "html" && format != "md" && format != "pdf" {
		problems = append(problems, "Unexpected format specified")
	}

	if len(problems) > 0 {
		return fmt.Errorf("%s", strings.Join(problems, "\n"))
	}

	return nil
}
