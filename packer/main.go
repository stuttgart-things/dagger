// Packer builds templates of VMs, and manages them in vCenter and Proxmox.
package main

import (
	"context"
	"dagger/packer/internal/dagger"
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

type Packer struct{}

// buildScript builds the template. The files with variables are created in the
// same step as the build and in a temporary directory, so that decrypted
// secrets do not stay in the cache of the engine.
const buildScript = `set -eu
[ -z "$VARS_FILE" ] || yq -o=json . "$VARS_FILE" >/vars/vars.json
[ -z "$SOPS_FILE" ] || sops decrypt --output-type json "$SOPS_FILE" >/vars/sops.json
exec packer build "$@"
`

// Bake builds a template with Packer and returns the log. A failed build is an
// error with the end of the log.
//
// Values for the variables are taken from vars-file, sops-file and vars. Later
// ones override earlier ones.
//
// +cache="never"
func (m *Packer) Bake(
	ctx context.Context,
	// Version of Packer
	// +optional
	// renovate: datasource=docker depName=hashicorp/packer
	// +default="1.16.3"
	packerVersion string,
	// Platform of the container with Packer
	// +optional
	// +default="linux_amd64"
	arch string,
	// Only install the plugins, without a build
	// +optional
	// +default=false
	initOnly bool,
	// Replace an existing template
	// +optional
	// +default=false
	force bool,
	// Address of Vault
	// +optional
	vaultAddr string,
	// ID of the AppRole for Vault
	// +optional
	vaultRoleID *dagger.Secret,
	// Secret ID of the AppRole for Vault
	// +optional
	vaultSecretID *dagger.Secret,
	// Token for Vault
	// +optional
	vaultToken *dagger.Secret,
	// Variables as name=value, separated by commas. Values with commas need a file
	// +optional
	vars string,
	// YAML file with variables, relative to the directory of the build
	// +optional
	varsFile string,
	// YAML file with variables that is encrypted with SOPS, relative to the
	// directory of the build
	// +optional
	sopsFile string,
	// Private age key for sops-file
	// +optional
	sopsAgeKey *dagger.Secret,
	// Path of the .pkr.hcl file in local-dir
	buildPath string,
	// Directory with the build
	localDir *dagger.Directory,
) (string, error) {
	const logFile = "/tmp/packer.log"
	packerFile := filepath.Base(buildPath)

	ctr := m.container(packerVersion, arch).
		WithMountedDirectory("/src", localDir.Directory(filepath.Dir(buildPath))).
		WithWorkdir("/src").
		WithEnvVariable("PACKER_LOG", "1").
		WithEnvVariable("PACKER_LOG_PATH", logFile).
		WithEnvVariable("VAULT_SKIP_VERIFY", "TRUE")
	if vaultAddr != "" {
		ctr = ctr.WithEnvVariable("VAULT_ADDR", vaultAddr)
	}
	for name, secret := range map[string]*dagger.Secret{
		"VAULT_TOKEN":     vaultToken,
		"VAULT_ROLE_ID":   vaultRoleID,
		"VAULT_SECRET_ID": vaultSecretID,
		"SOPS_AGE_KEY":    sopsAgeKey,
	} {
		if secret != nil {
			ctr = ctr.WithSecretVariable(name, secret)
		}
	}

	ctr = ctr.WithExec([]string{"packer", "init", packerFile})
	if initOnly {
		return ctr.File(logFile).Contents(ctx)
	}

	ctr = ctr.
		WithMountedTemp("/vars").
		WithEnvVariable("VARS_FILE", varsFile).
		WithEnvVariable("SOPS_FILE", sopsFile).
		WithEnvVariable("CACHE_BUSTER", time.Now().String()).
		WithExec(append([]string{"sh", "-c", buildScript, "build"},
			buildArgs(packerFile, vars, varsFile != "", sopsFile != "", force)...),
			dagger.ContainerWithExecOpts{Expect: dagger.ReturnTypeAny})
	code, err := ctr.ExitCode(ctx)
	if err != nil {
		return "", err
	}
	log, err := ctr.File(logFile).Contents(ctx)
	if err != nil {
		return "", fmt.Errorf("read the log of packer: %w", err)
	}
	if code != 0 {
		stderr, err := ctr.Stderr(ctx)
		if err != nil {
			return "", err
		}
		fmt.Println(log)
		return "", fmt.Errorf("packer build failed with exit code %d\n%s\n%s", code, lastLines(log, 50), stderr)
	}
	return log, nil
}

// buildArgs returns the arguments of packer build.
func buildArgs(packerFile, vars string, varsFile, sopsFile, force bool) []string {
	var args []string
	if force {
		args = append(args, "-force")
	}
	if varsFile {
		args = append(args, "-var-file=/vars/vars.json")
	}
	if sopsFile {
		args = append(args, "-var-file=/vars/sops.json")
	}
	for pair := range strings.SplitSeq(vars, ",") {
		if pair = strings.TrimSpace(pair); pair != "" {
			args = append(args, "-var", pair)
		}
	}
	return append(args, packerFile)
}

func lastLines(text string, count int) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	return strings.Join(lines[max(0, len(lines)-count):], "\n")
}
