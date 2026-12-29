package main

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

var (
	galaxyName = regexp.MustCompile(`^([a-z0-9_]+)\.([a-z0-9_]+)$`)
	// https://github.com/<owner>/<repo>/releases/download/<tag>/<name>-<version>.tar.gz
	releaseURL = regexp.MustCompile(`^https://github\.com/([^/]+/[^/]+)/releases/download/[^/]+/(.+)-([0-9][0-9.]*)\.tar\.gz$`)
	exact      = regexp.MustCompile(`^[0-9]+(\.[0-9]+)*$`)
)

// collection is an entry of a requirements file.
type collection struct {
	// Name to select it by: the Galaxy name or the file name of the release
	name string
	// Repository of a collection from a GitHub release, owner/repo
	repo    string
	current string
	// Latest version, empty if it was not looked up
	latest string
	// Why the version is not looked up
	skipped string

	// Value in the file to replace, and its replacement
	node *yaml.Node
	new  string
}

func (c *collection) outdated() bool {
	return c.latest != "" && newer(c.latest, c.current)
}

func (c *collection) String() string {
	switch {
	case c.skipped != "":
		return fmt.Sprintf("not checked  %s (%s)", c.name, c.skipped)
	case c.outdated():
		return fmt.Sprintf("outdated     %s %s -> %s", c.name, c.current, c.latest)
	default:
		return fmt.Sprintf("up to date   %s %s", c.name, c.current)
	}
}

// parseRequirements returns the collections of a requirements file.
func parseRequirements(content string) ([]*collection, error) {
	var file struct {
		Collections []yaml.Node `yaml:"collections"`
	}
	if err := yaml.Unmarshal([]byte(content), &file); err != nil {
		return nil, fmt.Errorf("parse requirements file: %w", err)
	}
	if len(file.Collections) == 0 {
		return nil, errors.New(`requirements file has no list "collections"`)
	}

	collections := make([]*collection, 0, len(file.Collections))
	for i := range file.Collections {
		var entry struct {
			Name    yaml.Node `yaml:"name"`
			Version yaml.Node `yaml:"version"`
			Source  string    `yaml:"source"`
		}
		node := &file.Collections[i]
		if node.Kind == yaml.ScalarNode {
			// Short form: only the name
			entry.Name = *node
		} else if err := node.Decode(&entry); err != nil {
			return nil, fmt.Errorf("parse requirements file: %w", err)
		}

		c := &collection{name: entry.Name.Value}
		if release := releaseURL.FindStringSubmatch(c.name); release != nil {
			c.repo, c.name, c.current = release[1], release[2], release[3]
			c.node = &entry.Name
		} else {
			c.current = entry.Version.Value
			c.node = &entry.Version
			switch {
			case !galaxyName.MatchString(c.name):
				c.skipped = "neither from Galaxy nor a GitHub release"
			case entry.Source != "":
				c.skipped = "has its own source"
			case !exact.MatchString(c.current):
				c.skipped = "no exact version"
			}
		}
		collections = append(collections, c)
	}
	return collections, nil
}

// apply returns the file with the latest versions. Only the values change:
// comments, quotes and empty lines stay.
func apply(content string, collections []*collection) string {
	lines := strings.Split(content, "\n")
	for _, c := range collections {
		if !c.outdated() {
			continue
		}
		line := lines[c.node.Line-1]
		start := c.node.Column - 1
		lines[c.node.Line-1] = line[:start] + strings.Replace(line[start:], c.node.Value, c.new, 1)
	}
	return strings.Join(lines, "\n")
}

// newer compares versions of numbers and dots.
func newer(a, b string) bool {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := range max(len(as), len(bs)) {
		var x, y int
		if i < len(as) {
			x, _ = strconv.Atoi(as[i])
		}
		if i < len(bs) {
			y, _ = strconv.Atoi(bs[i])
		}
		if x != y {
			return x > y
		}
	}
	return false
}
