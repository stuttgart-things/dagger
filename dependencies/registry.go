package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"time"
)

// Releases of a repository with several collections are mixed, so the latest
// one of a collection may be on a later page.
const maxReleasePages = 10

// registry looks up published versions.
type registry struct {
	galaxy string
	github string
	token  string
	// Waits between attempts, default one second and three seconds
	waits []time.Duration
}

type release struct {
	Draft      bool `json:"draft"`
	Prerelease bool `json:"prerelease"`
	Assets     []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

// lookUp sets the latest version of all collections that are not skipped. A
// failed lookup is an error: it must not look like "up to date".
func (r *registry) lookUp(ctx context.Context, collections []*collection) error {
	pages := map[string][]release{}
	for _, c := range collections {
		if c.skipped != "" {
			continue
		}
		var err error
		if c.repo != "" {
			err = r.latestRelease(ctx, c, pages)
		} else {
			err = r.latestGalaxy(ctx, c)
		}
		if err != nil {
			return fmt.Errorf("look up %s: %w", c.name, err)
		}
	}
	return nil
}

func (r *registry) latestGalaxy(ctx context.Context, c *collection) error {
	var index struct {
		HighestVersion struct {
			Version string `json:"version"`
		} `json:"highest_version"`
	}
	name := galaxyName.FindStringSubmatch(c.name)
	url := fmt.Sprintf("%s/api/v3/plugin/ansible/content/published/collections/index/%s/%s/", r.galaxy, name[1], name[2])
	if err := r.get(ctx, url, "", &index); err != nil {
		return err
	}
	if index.HighestVersion.Version == "" {
		return fmt.Errorf("%s has no version", url)
	}
	c.latest, c.new = index.HighestVersion.Version, index.HighestVersion.Version
	return nil
}

func (r *registry) latestRelease(ctx context.Context, c *collection, pages map[string][]release) error {
	asset := regexp.MustCompile(`^` + regexp.QuoteMeta(c.name) + `-([0-9][0-9.]*)\.tar\.gz$`)
	for page := 1; page <= maxReleasePages; page++ {
		url := fmt.Sprintf("%s/repos/%s/releases?per_page=100&page=%d", r.github, c.repo, page)
		releases, found := pages[url]
		if !found {
			if err := r.get(ctx, url, r.token, &releases); err != nil {
				return err
			}
			pages[url] = releases
		}
		for _, rel := range releases {
			if rel.Draft || rel.Prerelease {
				continue
			}
			for _, a := range rel.Assets {
				version := asset.FindStringSubmatch(a.Name)
				if version != nil && (c.latest == "" || newer(version[1], c.latest)) {
					c.latest, c.new = version[1], a.URL
				}
			}
		}
		if c.latest != "" {
			return nil
		}
		if len(releases) < 100 {
			break
		}
	}
	return fmt.Errorf("no release of %s has a file %s-<version>.tar.gz", c.repo, c.name)
}

// get decodes a JSON answer. Server errors and rate limits are tried again.
func (r *registry) get(ctx context.Context, url, token string, into any) error {
	waits := r.waits
	if waits == nil {
		waits = []time.Duration{time.Second, 3 * time.Second}
	}
	for attempt := 0; ; attempt++ {
		again, err := getOnce(ctx, url, token, into)
		if err == nil || !again || attempt == len(waits) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(waits[attempt]):
		}
	}
}

func getOnce(ctx context.Context, url, token string, into any) (again bool, err error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false, err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return true, err
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		again = res.StatusCode >= 500 || res.StatusCode == http.StatusTooManyRequests
		return again, fmt.Errorf("GET %s: %s", url, res.Status)
	}
	if err := json.NewDecoder(res.Body).Decode(into); err != nil {
		return false, fmt.Errorf("GET %s: %w", url, err)
	}
	return false, nil
}
