package main

import (
	"fmt"
	"path/filepath"
	"strings"
)

type pair struct{ name, value string }

// splitList splits a comma-separated list and drops empty entries.
func splitList(list string) []string {
	var entries []string
	for _, entry := range strings.Split(list, ",") {
		if entry = strings.TrimSpace(entry); entry != "" {
			entries = append(entries, entry)
		}
	}
	return entries
}

// parseDotenv returns the variables of a file with one NAME=value per line.
// Comments and blank lines are ignored. Errors name the line, never its content.
func parseDotenv(content string) ([]pair, error) {
	var variables []pair
	for i, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, value, found := strings.Cut(line, "=")
		name = strings.TrimSpace(name)
		if !found || name == "" {
			return nil, fmt.Errorf("env secrets line %d is not NAME=value", i+1)
		}
		variables = append(variables, pair{name, value})
	}
	return variables, nil
}

// exportNames maps every path to its name in the flat export directory. Two
// paths with the same name are refused, one would replace the other.
func exportNames(paths string) ([]pair, error) {
	var exports []pair
	seen := map[string]string{}
	for _, path := range splitList(paths) {
		name := filepath.Base(path)
		if other, ok := seen[name]; ok {
			return nil, fmt.Errorf("%s and %s would both be exported as %s", other, path, name)
		}
		seen[name] = path
		exports = append(exports, pair{name, path})
	}
	if len(exports) == 0 {
		return nil, fmt.Errorf("no path to export given")
	}
	return exports, nil
}
