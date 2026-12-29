package main

import (
	"dagger/go/internal/dagger"
	"path"
	"strings"
)

// BuildBinary builds a static binary and returns the directory with it.
func (m *Go) BuildBinary(
	// Directory with the go.mod
	src *dagger.Directory,
	// Version of Go, by default the one pinned in the module
	// +optional
	goVersion string,
	// Operating system to build for
	// +optional
	// +default="linux"
	os string,
	// Architecture to build for
	// +optional
	// +default="amd64"
	arch string,
	// File or package to build. A single file only works if it is the whole
	// package, otherwise use "." or "./cmd/app"
	// +optional
	// +default="main.go"
	goMainFile string,
	// Name of the binary
	// +optional
	// +default="main"
	binName string,
	// Variables to set as name=value and linker flags such as "-s -w", separated by semicolons
	// +optional
	ldflags string,
	// Package of the variables in ldflags, put in front of every name
	// +optional
	packageName string,
	// Variant of the golang image
	// +optional
	// +default="alpine"
	variant string,
) *dagger.Directory {
	args := []string{"go", "build", "-o", path.Join("/build", binName)}
	if ldflags != "" {
		args = append(args, "-ldflags", formatLdflags(ldflags, packageName))
	}

	return m.GetGoLangContainer(goVersion, variant).
		WithDirectory("/src", src).
		WithWorkdir("/src").
		WithEnvVariable("CGO_ENABLED", "0").
		WithEnvVariable("GOOS", os).
		WithEnvVariable("GOARCH", arch).
		WithExec(append(args, goMainFile)).
		Directory("/build")
}

// formatLdflags turns "version=1.0; -s -w" into "-X 'pkg/version=1.0' -s -w".
func formatLdflags(ldflags, pkg string) string {
	if pkg != "" {
		pkg = strings.TrimSuffix(pkg, "/") + "/"
	}

	var flags []string
	for part := range strings.SplitSeq(ldflags, ";") {
		part = strings.TrimSpace(part)
		switch {
		case part == "":
		case strings.HasPrefix(part, "-"):
			flags = append(flags, part)
		default:
			// Quoted, because the value may contain spaces. go build takes
			// either kind of quote, but knows no escaping.
			quote := "'"
			if strings.Contains(part, quote) {
				quote = `"`
			}
			flags = append(flags, "-X "+quote+pkg+part+quote)
		}
	}
	return strings.Join(flags, " ")
}
