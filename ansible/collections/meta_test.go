/*
Copyright © 2026 Patrick Hermann patrick.hermann@sva.de
*/

package collections

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

type galaxyFile struct {
	Namespace   string   `yaml:"namespace"`
	Name        string   `yaml:"name"`
	Version     string   `yaml:"version"`
	Readme      string   `yaml:"readme"`
	Authors     []string `yaml:"authors"`
	Description string   `yaml:"description"`
	License     []string `yaml:"license"`
	LicenseFile string   `yaml:"license_file"`
	Tags        []string `yaml:"tags"`
	Repository  string   `yaml:"repository"`
	Homepage    string   `yaml:"homepage"`
	Issues      string   `yaml:"issues"`
}

// RENDERS GalaxyConfig FROM A collection.yaml AND PARSES THE RESULT BACK
func renderGalaxy(t *testing.T, collectionFile string) galaxyFile {
	t.Helper()

	content := NewContent()
	if err := content.Add([]byte(collectionFile)); err != nil {
		t.Fatal(err)
	}

	rendered := RenderTemplate(GalaxyConfig, BuildGalaxyMeta(content.Meta, "26.4.379"))

	var parsed galaxyFile
	if err := yaml.Unmarshal([]byte(rendered), &parsed); err != nil {
		t.Fatalf("rendered galaxy.yml is not valid YAML: %v\n---\n%s", err, rendered)
	}

	return parsed
}

// A COLLECTION THAT DECLARES NOTHING BUT name/namespace MUST NOT SHIP
// PLACEHOLDER METADATA OR THE WRONG LICENSE
func TestBuildGalaxyMetaAppliesDefaults(t *testing.T) {
	parsed := renderGalaxy(t, `---
name: baseos
namespace: sthings
`)

	if parsed.Namespace != "sthings" || parsed.Name != "baseos" || parsed.Version != "26.4.379" {
		t.Errorf("unexpected identity: %+v", parsed)
	}

	if len(parsed.License) != 1 || parsed.License[0] != "Apache-2.0" {
		t.Errorf("license = %v, want [Apache-2.0]", parsed.License)
	}

	for _, author := range parsed.Authors {
		if strings.Contains(author, "example.com") {
			t.Errorf("placeholder author leaked: %q", author)
		}
	}

	for field, value := range map[string]string{
		"description": parsed.Description,
		"repository":  parsed.Repository,
		"homepage":    parsed.Homepage,
		"issues":      parsed.Issues,
	} {
		if strings.Contains(value, "example.com") || strings.Contains(value, "your collection") {
			t.Errorf("placeholder %s leaked: %q", field, value)
		}
	}
}

// VALUES DECLARED IN collection.yaml MUST WIN OVER THE DEFAULTS
func TestBuildGalaxyMetaHonoursDeclaredValues(t *testing.T) {
	parsed := renderGalaxy(t, `---
name: container
namespace: sthings
description: container collection
license:
  - MIT
tags:
  - container
  - k8s
repository: https://github.com/stuttgart-things/ansible
issues: https://github.com/stuttgart-things/ansible/issues
`)

	if len(parsed.License) != 1 || parsed.License[0] != "MIT" {
		t.Errorf("license = %v, want [MIT]", parsed.License)
	}

	if parsed.Description != "container collection" {
		t.Errorf("description = %q", parsed.Description)
	}

	if len(parsed.Tags) != 2 || parsed.Tags[0] != "container" || parsed.Tags[1] != "k8s" {
		t.Errorf("tags = %v, want [container k8s]", parsed.Tags)
	}
}

// REGRESSION: RENDERING RAN THROUGH html/template, WHICH ESCAPED THE QUOTES
// AND ANGLE BRACKETS OF AN AUTHOR ENTRY INTO &#34; / &lt; AND BROKE THE YAML
func TestRenderTemplateDoesNotHTMLEscape(t *testing.T) {
	parsed := renderGalaxy(t, `---
name: baseos
namespace: sthings
authors:
  - patrick hermann <patrick.hermann@sva.de>
`)

	if len(parsed.Authors) != 1 {
		t.Fatalf("authors = %v, want 1 entry", parsed.Authors)
	}

	if parsed.Authors[0] != "patrick hermann <patrick.hermann@sva.de>" {
		t.Errorf("author was mangled: %q", parsed.Authors[0])
	}
}

// REGRESSION: SCALARS WERE INTERPOLATED RAW, SO A COLON BROKE THE YAML, A '#'
// SILENTLY TRUNCATED THE VALUE AND A QUOTE ESCAPED license_file's WRAPPING
func TestBuildGalaxyMetaQuotesScalars(t *testing.T) {
	for _, tc := range []struct {
		name        string
		declared    string
		description string
		licenseFile string
	}{
		{
			name:        "colon",
			declared:    "description: 'baseos: the linux collection'",
			description: "baseos: the linux collection",
		},
		{
			name:        "hash",
			declared:    "description: 'roles #1 for linux'",
			description: "roles #1 for linux",
		},
		{
			name:        "quote",
			declared:    `license_file: "it's.txt"`,
			description: GalaxyDefaults["description"].(string),
			licenseFile: "it's.txt",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parsed := renderGalaxy(t, "---\nname: baseos\nnamespace: sthings\n"+tc.declared+"\n")

			if parsed.Description != tc.description {
				t.Errorf("description = %q, want %q", parsed.Description, tc.description)
			}

			if parsed.LicenseFile != tc.licenseFile {
				t.Errorf("license_file = %q, want %q", parsed.LicenseFile, tc.licenseFile)
			}
		})
	}
}

// REGRESSION: OPTIONAL FIELDS ARE ONLY WRITTEN WHEN DECLARED, SO A COLLECTION
// THAT OMITS THEM USED TO INHERIT THE PREVIOUSLY PROCESSED COLLECTION'S VALUES
// INSTEAD OF THE DEFAULTS
func TestAddDoesNotLeakBetweenCollections(t *testing.T) {
	content := NewContent()
	for _, file := range []string{
		"---\nname: container\nnamespace: sthings\ndescription: container collection\nlicense:\n  - MIT\ntags:\n  - k8s\n",
		"---\nname: baseos\nnamespace: sthings\n",
	} {
		if err := content.Add([]byte(file)); err != nil {
			t.Fatal(err)
		}
	}

	var parsed galaxyFile
	rendered := RenderTemplate(GalaxyConfig, BuildGalaxyMeta(content.Meta, "26.4.379"))
	if err := yaml.Unmarshal([]byte(rendered), &parsed); err != nil {
		t.Fatalf("rendered galaxy.yml is not valid YAML: %v\n---\n%s", err, rendered)
	}

	if parsed.Name != "baseos" {
		t.Fatalf("name = %q, want baseos", parsed.Name)
	}

	if parsed.Description != GalaxyDefaults["description"].(string) {
		t.Errorf("description leaked from previous collection: %q", parsed.Description)
	}

	if len(parsed.License) != 1 || parsed.License[0] != "Apache-2.0" {
		t.Errorf("license leaked from previous collection: %v", parsed.License)
	}

	if len(parsed.Tags) != 0 {
		t.Errorf("tags leaked from previous collection: %v", parsed.Tags)
	}
}

// EVERY KIND OF CONTENT ENDS UP IN ITS OWN MAP, ACROSS SEVERAL FILES
func TestAddCollectsContent(t *testing.T) {
	content := NewContent()
	for _, file := range []string{
		"playbooks:\n  - name: a\n    play: play-a\nvars:\n  - name: v\n    file: vars-v\n",
		"playbooks:\n  - name: b\n    play: play-b\ntemplates:\n  - name: t\n    file: template-t\nmodules:\n  - name: m\n    file: module-m\nrequirements: req\n",
	} {
		if err := content.Add([]byte(file)); err != nil {
			t.Fatal(err)
		}
	}

	want := &Content{
		Playbooks:    map[string]string{"a": "play-a", "b": "play-b"},
		Vars:         map[string]string{"v": "vars-v"},
		Templates:    map[string]string{"t": "template-t"},
		Modules:      map[string]string{"m": "module-m"},
		Meta:         map[string]string{},
		Requirements: "req",
	}
	if !reflect.DeepEqual(content, want) {
		t.Errorf("content = %+v, want %+v", content, want)
	}
}

func TestAddReportsInvalidYAML(t *testing.T) {
	if err := NewContent().Add([]byte("playbooks:\n  - name: a\n play: broken\n")); err == nil {
		t.Error("invalid YAML was accepted")
	}
}

// THE GENERATED VERSION HAS TO GROW, ACROSS DAYS, MONTHS AND YEARS
func TestGeneratedVersion(t *testing.T) {
	for date, want := range map[string]string{
		"2026-01-02T00:05:00Z": "26.102.5",
		"2026-12-30T23:59:00Z": "26.1230.1439",
	} {
		now, err := time.Parse(time.RFC3339, date)
		if err != nil {
			t.Fatal(err)
		}
		if got := generatedVersion(now); got != want {
			t.Errorf("%s = %s, want %s", date, got, want)
		}
	}
}
