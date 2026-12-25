package main

import (
	"context"
	"dagger/kubernetes/internal/dagger"
	"strings"
)

// CheckResourceStatus returns whether a resource exists. It is an error if the
// cluster cannot answer, e.g. because it is down or does not know the kind.
//
// +cache="never"
func (m *Kubernetes) CheckResourceStatus(
	ctx context.Context,
	// Kind of the resource, e.g. secret or pod
	kind string,
	// Name of the resource
	name string,
	// Namespace of the resource, empty for cluster-wide resources
	namespace string,
	kubeConfig *dagger.Secret,
) (bool, error) {
	ctr, err := m.container(kubeConfig)
	if err != nil {
		return false, err
	}

	args := []string{"kubectl", "get", kind, name, "--ignore-not-found", "--output", "name"}
	if namespace != "" {
		args = append(args, "--namespace", namespace)
	}

	res, err := run(ctx, ctr, args)
	if err != nil {
		return false, err
	}
	if res.exitCode != 0 {
		return false, res.failure("kubectl get")
	}

	return strings.TrimSpace(res.stdout) != "", nil
}
