package main

import (
	"context"
	"dagger/kubernetes/internal/dagger"
	"errors"
	"fmt"
	"strings"
	"time"
)

const kubeConfigPath = "/root/.kube/config"

// container returns an image with kubectl, helm, git, curl, jq and yq, logged
// in to the cluster of kubeConfig. Every following step runs again on each
// call: +cache="never" only covers the function, not the layers.
func (m *Kubernetes) container(kubeConfig *dagger.Secret) (*dagger.Container, error) {
	if kubeConfig == nil {
		return nil, errors.New("a kubeconfig for the cluster is required")
	}

	return dag.Container().
		From("alpine/k8s:"+m.KubectlVersion).
		WithMountedSecret(kubeConfigPath, kubeConfig).
		WithEnvVariable("KUBECONFIG", kubeConfigPath).
		WithEnvVariable("CACHE_BUSTER", time.Now().Format(time.RFC3339Nano)), nil
}

// result is the outcome of a command that is allowed to fail.
type result struct {
	exitCode       int
	stdout, stderr string
}

// run executes args and returns the outcome. The error is only set if the
// command could not be run at all.
func run(ctx context.Context, ctr *dagger.Container, args []string) (*result, error) {
	ctr = ctr.WithExec(args, dagger.ContainerWithExecOpts{Expect: dagger.ReturnTypeAny})

	exitCode, err := ctr.ExitCode(ctx)
	if err != nil {
		return nil, err
	}
	stdout, err := ctr.Stdout(ctx)
	if err != nil {
		return nil, err
	}
	stderr, err := ctr.Stderr(ctx)
	if err != nil {
		return nil, err
	}

	return &result{exitCode: exitCode, stdout: stdout, stderr: stderr}, nil
}

// failure describes a command that ended with an exit code other than 0.
func (r *result) failure(name string) error {
	return fmt.Errorf("%s failed with exit code %d: %s", name, r.exitCode, strings.TrimSpace(r.stderr))
}
