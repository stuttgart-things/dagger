// Crane copies images between registries and resolves tags to digests, without
// a Docker daemon.
package main

import (
	"context"
	"crypto/rand"
	"dagger/crane/internal/dagger"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

type Crane struct {
	// +private
	Version string
}

func New(
	// Version of crane
	// +optional
	// renovate: datasource=github-releases depName=google/go-containerregistry
	// +default="0.22.1"
	version string,
) *Crane {
	return &Crane{Version: version}
}

// login is the login for a registry.
type login struct {
	registry string
	username string
	password *dagger.Secret
}

// newLogin returns nil without credentials. The registry is that of ref,
// unless it is given.
func newLogin(registry, ref, username string, password *dagger.Secret) (*login, error) {
	if (username == "") != (password == nil) {
		return nil, fmt.Errorf("the login for %s needs both a username and a password", ref)
	}
	if username == "" {
		return nil, nil
	}
	if registry == "" {
		registry = registryOf(ref)
	}
	return &login{registry, username, password}, nil
}

// registryOf returns the registry of a reference. One without a host is on
// Docker Hub.
func registryOf(ref string) string {
	host, _, found := strings.Cut(ref, "/")
	if found && (strings.ContainsAny(host, ".:") || host == "localhost") {
		return host
	}
	return "docker.io"
}

// container returns a container with crane that is logged in. The logins are
// added to dockerConfig.
func (m *Crane) container(ctx context.Context, dockerConfig *dagger.Secret, logins ...*login) (*dagger.Container, error) {
	image := "gcr.io/go-containerregistry/crane:v" + strings.TrimPrefix(m.Version, "v")
	if m.Version == "latest" {
		image = "gcr.io/go-containerregistry/crane:latest"
	}
	ctr, err := retry(ctx, "pull of "+image, func() (*dagger.Container, error) {
		return dag.Container().From(image).Sync(ctx)
	})
	if err != nil {
		return nil, err
	}

	config := "{}"
	if dockerConfig != nil {
		if config, err = dockerConfig.Plaintext(ctx); err != nil {
			return nil, err
		}
	}
	for _, l := range logins {
		if l == nil {
			continue
		}
		password, err := l.password.Plaintext(ctx)
		if err != nil {
			return nil, err
		}
		if config, err = addLogin(config, l.registry, l.username, password); err != nil {
			return nil, err
		}
	}
	if config == "{}" {
		return ctr, nil
	}

	// The name is random: names of secrets can appear in traces.
	secret := dag.SetSecret("docker-config-"+rand.Text(), config)
	return ctr.
		WithUser("0").
		WithEnvVariable("DOCKER_CONFIG", "/docker").
		WithMountedSecret("/docker/config.json", secret), nil
}

// addLogin adds a login to the content of a Docker config.json.
func addLogin(config, registry, username, password string) (string, error) {
	parsed := map[string]any{}
	if err := json.Unmarshal([]byte(config), &parsed); err != nil {
		// Without the error, which could contain a part of the file.
		return "", errors.New("the Docker config is not valid JSON")
	}
	auths, _ := parsed["auths"].(map[string]any)
	if auths == nil {
		auths = map[string]any{}
	}
	switch registry {
	case "docker.io", "index.docker.io", "registry-1.docker.io":
		registry = "https://index.docker.io/v1/"
	}
	auths[registry] = map[string]string{
		"auth": base64.StdEncoding.EncodeToString([]byte(username + ":" + password)),
	}
	parsed["auths"] = auths
	content, err := json.Marshal(parsed)
	return string(content), err
}

// crane runs crane and returns its output. It never comes from the cache: tags
// move, and a cached copy copies nothing.
func crane(ctx context.Context, ctr *dagger.Container, insecure bool, args ...string) (string, error) {
	command := append([]string{"/ko-app/crane"}, args...)
	if insecure {
		command = append(command, "--insecure")
	}
	return retry(ctx, "crane "+strings.Join(args, " "), func() (string, error) {
		out, err := ctr.
			WithEnvVariable("CACHE_BUSTER", time.Now().Format(time.RFC3339Nano)).
			WithExec(command).
			Stdout(ctx)
		var failed *dagger.ExecError
		if errors.As(err, &failed) {
			return "", errors.New(strings.TrimSpace(failed.Stderr))
		}
		return strings.TrimSpace(out), err
	})
}
