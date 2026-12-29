package main

import "testing"

func TestFormatLdflags(t *testing.T) {
	for _, test := range []struct{ ldflags, pkg, want string }{
		{"version=1.0; date=2026-01-01 10:00;", "", "-X 'version=1.0' -X 'date=2026-01-01 10:00'"},
		{"cmd.version=1=2", "github.com/acme/app", "-X 'github.com/acme/app/cmd.version=1=2'"},
		{"cmd.version=1", "github.com/acme/app/", "-X 'github.com/acme/app/cmd.version=1'"},
		{"-s -w; main.v=it's", "", `-s -w -X "main.v=it's"`},
	} {
		if got := formatLdflags(test.ldflags, test.pkg); got != test.want {
			t.Errorf("formatLdflags(%q, %q) = %q, want %q", test.ldflags, test.pkg, got, test.want)
		}
	}
}
