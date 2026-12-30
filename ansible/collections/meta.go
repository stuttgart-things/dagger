/*
Copyright © 2024 Patrick Hermann patrick.hermann@sva.de
*/

package collections

import (
	"fmt"
	"time"
)

var GalaxyConfig = `### REQUIRED
namespace: {{ .namespace }}
name: {{ .name }}
version: {{ .version }}
readme: README.md
authors: {{ .authors }}

### OPTIONAL
description: {{ .description }}
license: {{ .license }}
license_file: {{ .license_file }}
tags: {{ .tags }}
dependencies: {}
repository: {{ .repository }}
documentation: {{ .documentation }}
homepage: {{ .homepage }}
issues: {{ .issues }}
build_ignore: []
`

// FALLBACKS FOR GALAXY FIELDS A COLLECTION DOES NOT DECLARE ITSELF.
// HELD AS NATIVE GO VALUES AND ENCODED ON RENDER, LIKE THE DECLARED ONES.
var GalaxyDefaults = map[string]interface{}{
	"authors":       []string{"stuttgart-things"},
	"description":   "ansible collection built by stuttgart-things",
	"license":       []string{"Apache-2.0"},
	"license_file":  "",
	"tags":          []string{},
	"repository":    "https://github.com/stuttgart-things/ansible",
	"documentation": "https://github.com/stuttgart-things/ansible",
	"homepage":      "https://github.com/stuttgart-things/ansible",
	"issues":        "https://github.com/stuttgart-things/ansible/issues",
}

// BUILDS THE RENDER DATA FOR GalaxyConfig FROM THE PARSED COLLECTION META,
// FALLING BACK TO GalaxyDefaults FOR EVERY FIELD THE COLLECTION LEAVES UNSET.
// OPTIONAL FIELDS ARE ENCODED YAML FRAGMENTS SO A COLON, '#' OR QUOTE IN A
// VALUE CANNOT BREAK OR TRUNCATE THE RENDERED galaxy.yml
func BuildGalaxyMeta(meta map[string]string, version string) map[string]interface{} {
	galaxyMeta := map[string]interface{}{
		"namespace": meta["namespace"],
		"name":      meta["name"],
		"version":   version,
	}

	for field, fallback := range GalaxyDefaults {
		// meta HOLDS VALUES ALREADY ENCODED BY setMetaString/setMetaList
		if value := meta[field]; value != "" {
			galaxyMeta[field] = value
			continue
		}

		encoded, ok := encodeGalaxyValue(field, fallback)
		if !ok {
			continue
		}
		galaxyMeta[field] = encoded
	}

	return galaxyMeta
}

// GenerateSemanticVersion returns a version from the current time, for callers
// that do not supply one.
func GenerateSemanticVersion() string {
	return generatedVersion(time.Now().UTC())
}

// generatedVersion returns YY.MMDD.<minute of the day>. The first two parts are
// those of the release workflow, which uses the number of commits as the third.
func generatedVersion(now time.Time) string {
	return fmt.Sprintf("%d.%d%02d.%d", now.Year()%100, int(now.Month()), now.Day(), now.Hour()*60+now.Minute())
}
