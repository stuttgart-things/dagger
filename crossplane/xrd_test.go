package main

import (
	"slices"
	"testing"
)

func TestKcl2xrdFlags(t *testing.T) {
	for flags, want := range map[string][]string{
		"": {},
		"-i cloudinit.k,-v v1beta1,-o cloudinit-xrd.yaml": {"-v", "v1beta1"},
		"-v,v1beta1,--with-claims":                        {"-v", "v1beta1", "--with-claims"},
		"--input=a.k,--group=example.com":                 {"--group=example.com"},
		"--with-claims,-i":                                {"--with-claims"},
	} {
		if got := kcl2xrdFlags(flags); !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", flags, got, want)
		}
	}
}
