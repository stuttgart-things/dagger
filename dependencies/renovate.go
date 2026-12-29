package main

import (
	"context"
	"dagger/dependencies/internal/dagger"
	"fmt"
	"path"
	"time"
)

// Dagger sets OTEL_* and TRACEPARENT for every exec. Renovate would then add
// trace IDs to every log line and fail if it cannot deliver its traces.
const renovateScript = `
for name in $(env | sed -n 's/^\(OTEL_[A-Z_]*\|TRACEPARENT\)=.*/\1/p'); do unset "$name"; done
exec renovate "$1"
`

// RenovateDryRun runs Renovate against a GitHub repository without changing
// it and returns the log. "DRY-RUN" marks what Renovate would do.
// +cache="never"
func (m *Dependencies) RenovateDryRun(
	ctx context.Context,
	// Repository to scan, e.g. stuttgart-things/dagger
	repo string,
	// GitHub token that can read the repository
	githubToken *dagger.Secret,
	// Global Renovate configuration. The one in the repository is always used
	// +optional
	config *dagger.File,
) (string, error) {
	ctr := dag.Container().
		From("renovate/renovate:"+m.RenovateVersion).
		WithEnvVariable("RENOVATE_DRY_RUN", "full").
		WithEnvVariable("RENOVATE_PLATFORM", "github").
		WithEnvVariable("RENOVATE_AUTODISCOVER", "false").
		WithEnvVariable("LOG_LEVEL", "info").
		WithSecretVariable("GITHUB_COM_TOKEN", githubToken).
		WithSecretVariable("RENOVATE_TOKEN", githubToken)

	if config != nil {
		// Renovate picks the parser by the extension.
		name, err := config.Name(ctx)
		if err != nil {
			return "", err
		}
		file := path.Join("/etc/renovate", name)
		ctr = ctr.
			WithMountedFile(file, config).
			WithEnvVariable("RENOVATE_CONFIG_FILE", file)
	}

	ctr = ctr.
		WithEnvVariable("CACHE_BUSTER", time.Now().UTC().Format(time.RFC3339Nano)).
		WithExec(
			[]string{"sh", "-c", renovateScript, "sh", repo},
			dagger.ContainerWithExecOpts{Expect: dagger.ReturnTypeAny},
		)

	code, err := ctr.ExitCode(ctx)
	if err != nil {
		return "", err
	}
	log, err := ctr.CombinedOutput(ctx)
	if err != nil {
		return "", err
	}
	if code != 0 {
		return "", fmt.Errorf("renovate failed with exit code %d:\n%s", code, log)
	}

	return log, nil
}
