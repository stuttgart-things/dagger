package main

import (
	"context"
	"dagger/kubernetes/internal/dagger"
	"errors"
	"fmt"
	"strings"
)

// Command runs a kubectl operation, e.g. get, describe or delete, and returns
// its output. It fails if kubectl fails, see ignoreErrors.
//
// +cache="never"
func (m *Kubernetes) Command(
	ctx context.Context,
	// +optional
	// +default="get"
	operation string,
	// Kind and further arguments, e.g. "secret my-secret -o json". Read by a
	// shell, so quote special characters
	// +optional
	// +default="pods"
	resourceKind string,
	// Namespace, ALL for all namespaces, or empty for cluster-wide resources
	// +optional
	namespace string,
	// Kubeconfig for the cluster (required)
	// +optional
	kubeConfig *dagger.Secret,
	// Shell command that filters the output, e.g. "grep ingress". No match is
	// not an error
	// +optional
	additionalCommand string,
	// Return the output and the error messages instead of failing
	// +optional
	// +default=false
	ignoreErrors bool,
) (string, error) {
	ctr, err := m.container(kubeConfig)
	if err != nil {
		return "", err
	}

	command := "kubectl " + operation + " " + resourceKind
	switch namespace {
	case "":
	case "ALL", "all", "*":
		command += " -A"
	default:
		command += " -n " + namespace
	}

	if additionalCommand != "" {
		command = fmt.Sprintf(filterScript, command, additionalCommand, kubectlFailed)
	}

	res, err := run(ctx, ctr, []string{"bash", "-c", command})
	if err != nil {
		return "", err
	}

	// grep ends with 1 and without a message if nothing matches.
	noMatch := additionalCommand != "" && res.exitCode == 1 && res.stderr == ""

	switch {
	case res.exitCode == 0 || noMatch:
		if res.stdout == "" && additionalCommand == "" {
			// e.g. "No resources found in default namespace."
			return res.stderr, nil
		}
		return res.stdout, nil
	case ignoreErrors:
		return res.stdout + res.stderr, nil
	case additionalCommand != "" && res.exitCode != kubectlFailed:
		return "", res.failure("additional-command")
	default:
		return "", res.failure("kubectl " + operation)
	}
}

// kubectlFailed is the exit code of filterScript if kubectl failed and not the
// filter.
const kubectlFailed = 100

// filterScript pipes a kubectl command through a filter. The filter is on its
// own line, because it may end with a comment. The messages of kubectl are only
// shown if it fails, so that stderr is otherwise the one of the filter. 141 is
// kubectl being stopped by a filter that has read enough, like head.
const filterScript = `{
%s
} 2>/tmp/kubectl.err | {
%s
}
status=("${PIPESTATUS[@]}")
case "${status[0]}" in 0 | 141) exit "${status[1]}" ;; esac
cat /tmp/kubectl.err >&2
exit %d`

// Kubectl applies or manages Kubernetes manifests from files or URLs.
//
// +cache="never"
func (m *Kubernetes) Kubectl(
	ctx context.Context,
	// Kubectl operation (apply, delete, create, etc.)
	// +optional
	// +default="apply"
	operation string,
	// Source file (local file from Dagger)
	// +optional
	sourceFile *dagger.File,
	// URL source (e.g., https://raw.githubusercontent.com/org/repo/main/manifest.yaml)
	// +optional
	urlSource string,
	// Kustomize directory URL (e.g., https://github.com/org/repo/path/to/kustomize)
	// +optional
	kustomizeSource string,
	// Namespace for the operation
	// +optional
	namespace string,
	// Kubeconfig for the cluster (required)
	// +optional
	kubeConfig *dagger.Secret,
	// Use server-side apply (only valid with apply operation)
	// +optional
	// +default=false
	serverSide bool,
	// Additional kubectl flags (e.g., "--dry-run=client -o yaml")
	// +optional
	additionalFlags string,
) (string, error) {

	if operation == "" {
		operation = "apply"
	}

	ctr, err := m.container(kubeConfig)
	if err != nil {
		return "", err
	}

	args := []string{"kubectl", operation}

	switch {
	case sourceFile != nil:
		const manifestPath = "/tmp/manifest.yaml"
		ctr = ctr.WithMountedFile(manifestPath, sourceFile)
		args = append(args, "-f", manifestPath)
	case kustomizeSource != "":
		args = append(args, "-k", kustomizeSource)
	case urlSource != "":
		args = append(args, "-f", urlSource)
	default:
		return "", errors.New("either sourceFile, urlSource, or kustomizeSource must be provided")
	}

	if serverSide && operation == "apply" {
		args = append(args, "--server-side")
	}

	if namespace != "" {
		args = append(args, "-n", namespace)
	}

	args = append(args, strings.Fields(additionalFlags)...)

	out, err := ctr.WithExec(args).Stdout(ctx)
	if err != nil {
		var execErr *dagger.ExecError
		if errors.As(err, &execErr) {
			return "", fmt.Errorf("kubectl error: %w\nstderr: %s", err, execErr.Stderr)
		}
		return "", fmt.Errorf("kubectl error: %w", err)
	}

	return out, nil
}
