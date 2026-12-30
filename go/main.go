// Go lints, tests, scans, builds and releases Go projects, as binaries with
// go build and goreleaser or as container images with ko.
package main

type Go struct{}

// Version of Go for all functions that are not given another one.
//
// renovate: datasource=golang-version depName=golang
const defaultGoVersion = "1.27.5"

// or returns the value or, if it is empty, the default.
func or(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
