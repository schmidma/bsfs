package options

import (
	"bytes"
	"flag"
	"strings"
	"testing"
)

func TestUsageOmitsCredentials(t *testing.T) {
	t.Setenv("BS_TOKEN_ID", "env-token-id")
	t.Setenv("BS_TOKEN_SECRET", "env-token-secret")

	for _, arg := range []string{"--help", "--unknown"} {
		t.Run(arg, func(t *testing.T) {
			var output bytes.Buffer
			flags := flag.NewFlagSet("bsfs", flag.ContinueOnError)
			flags.SetOutput(&output)
			if _, err := parseOptions(flags, []string{arg}); err == nil {
				t.Fatal("expected parsing to stop and print usage")
			}
			usage := output.String()
			if !strings.Contains(usage, "-api-token-secret") {
				t.Fatal("expected usage including token options")
			}
			if strings.Contains(usage, "env-token-id") || strings.Contains(usage, "env-token-secret") {
				t.Fatal("usage exposed environment credentials")
			}
		})
	}
}

func TestTokenPrecedence(t *testing.T) {
	t.Setenv("BS_TOKEN_ID", "env-id")
	t.Setenv("BS_TOKEN_SECRET", "env-secret")

	for _, tc := range []struct {
		args       []string
		id, secret string
	}{
		{[]string{"/mnt"}, "env-id", "env-secret"},
		{[]string{"-api-token-id=cli-id", "-api-token-secret=cli-secret", "/mnt"}, "cli-id", "cli-secret"},
		{[]string{"-api-token-secret=", "/mnt"}, "env-id", ""},
	} {
		opts, err := parseOptions(flag.NewFlagSet("bsfs", flag.ContinueOnError), tc.args)
		if err != nil {
			t.Fatal(err)
		}
		if opts.ApiTokenId != tc.id || opts.ApiTokenSecret != tc.secret {
			t.Errorf("unexpected token selection for %v", tc.args)
		}
	}
}
