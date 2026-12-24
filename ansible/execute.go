package main

import (
	"context"
	"dagger/ansible/internal/dagger"
	"fmt"
	"path/filepath"
	"strings"
)

// executePlaybooks is a private helper that sets up and runs Ansible playbooks.
// It returns the container after all playbooks have been executed.
func (m *Ansible) executePlaybooks(
	ctx context.Context,
	src *dagger.Directory,
	playbooks string,
	requirements *dagger.File,
	inventory *dagger.File,
	parameters string,
	vaultAppRoleID *dagger.Secret,
	vaultSecretID *dagger.Secret,
	vaultUrl *dagger.Secret,
	sshUser *dagger.Secret,
	sshPassword *dagger.Secret, // pragma: allowlist secret
	envSecrets *dagger.Secret,
	ansibleVersion string,
) (*dagger.Container, error) {

	workDir := "/src"

	ansible := m.container(m.BaseImage, ansibleVersion)

	if src != nil {
		ansible = ansible.
			WithDirectory(workDir, src).
			WithWorkdir(workDir).
			WithEnvVariable("ANSIBLE_HOST_KEY_CHECKING", "False")
	}

	// Vault AppRole env for playbooks that log in themselves (hashi_vault
	// lookups). Set inline rather than through the vault module: calling a
	// dependency module makes the engine load it (git fetch + go build) on
	// every run, ~1.5 min for three env vars, and on 2026-11-16 a LabUL deploy
	// hung there for 70 min (stuttgart-things/stuttgart-things#4681).
	if vaultAppRoleID != nil {
		ansible = ansible.WithSecretVariable("VAULT_ROLE_ID", vaultAppRoleID)
	}
	if vaultSecretID != nil { // pragma: allowlist secret
		ansible = ansible.WithSecretVariable("VAULT_SECRET_ID", vaultSecretID)
	}
	if vaultUrl != nil {
		ansible = ansible.WithSecretVariable("VAULT_ADDR", vaultUrl)
	}

	// Set SSH credentials as env vars for lookup inside extra-vars
	if sshUser != nil {
		ansible = ansible.WithSecretVariable("ANSIBLE_USER", sshUser)
	}
	if sshPassword != nil { // pragma: allowlist secret
		ansible = ansible.WithSecretVariable("ANSIBLE_PASSWORD", sshPassword)
	}

	// Caller-supplied environment. Playbooks that resolve values with
	// lookup('env', ...) read them on the controller -- this container -- not on
	// the target, so they have to be set here.
	//
	// This takes one dotenv-formatted secret rather than a list of secrets
	// because a []Secret parameter cannot be passed from the dagger CLI: even a
	// well-formed env://NAME is rejected with "malformed secret config at index
	// 0", while the same URI works for a scalar Secret.
	if envSecrets != nil { // pragma: allowlist secret
		dotenv, err := envSecrets.Plaintext(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to read env secrets: %w", err)
		}

		for i, line := range strings.Split(dotenv, "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}

			name, value, found := strings.Cut(line, "=")
			name = strings.TrimSpace(name)
			if !found || name == "" {
				return nil, fmt.Errorf("env secrets line %d is not NAME=value", i+1)
			}

			// Re-wrap as its own secret so the value stays masked downstream.
			ansible = ansible.WithSecretVariable(name, dag.SetSecret(name, value))
		}
	}

	// MOUNT AND INSTALL REQUIREMENTS
	if requirements != nil {
		reqPath := workDir + "/requirements.yml"
		ansible = ansible.WithMountedFile(reqPath, requirements).
			WithExec([]string{"ansible-galaxy", "install", "-r", reqPath})
	}

	// MOUNT INVENTORY
	if inventory != nil {
		ansible = ansible.WithMountedFile(workDir+"/inventory", inventory)
	}

	// SPLIT PLAYBOOKS
	playbookList := strings.Split(playbooks, ",")

	// RUN EACH PLAYBOOK
	for _, playbook := range playbookList {
		playbook = strings.TrimSpace(playbook)
		if playbook == "" {
			continue
		}

		cmd := []string{"ansible-playbook", playbook, "-vv"}
		if inventory != nil {
			cmd = append(cmd, "-i", "inventory")
		}

		if sshUser != nil && sshPassword != nil { // pragma: allowlist secret
			cmd = append(cmd, "--extra-vars", strings.Join([]string{
				"ansible_user='{{ lookup(\"env\", \"ANSIBLE_USER\") }}'",
				"ansible_password='{{ lookup(\"env\", \"ANSIBLE_PASSWORD\") }}'",
			}, " "))
		}

		// Parameters get their own --extra-vars so they can be a JSON object
		// ('{"bin": {...}}', typed) or @file, not only key=value pairs.
		// Later --extra-vars win, as before when they were appended last.
		if parameters != "" {
			cmd = append(cmd, "--extra-vars", parameters)
		}

		var err error
		ansible, err = ansible.WithExec(cmd).Sync(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to execute playbook %s: %w", playbook, err)
		}
	}

	return ansible, nil
}

// EXECUTE ANSIBLE
func (m *Ansible) Execute(
	ctx context.Context,
	// +optional
	src *dagger.Directory,
	playbooks string,
	// +optional
	requirements *dagger.File,
	// +optional
	inventory *dagger.File,
	// Passed as one --extra-vars: space-separated key=value pairs, a JSON
	// object (typed, e.g. nested dicts/lists) or @file
	// +optional
	parameters string,
	// +optional
	vaultAppRoleID *dagger.Secret,
	// +optional
	vaultSecretID *dagger.Secret,
	// +optional
	vaultUrl *dagger.Secret,
	// +optional
	sshUser *dagger.Secret,
	// +optional
	sshPassword *dagger.Secret,
	// Extra environment variables for the Ansible container, as a secret in
	// dotenv format (NAME=value per line, # comments and blanks ignored). For
	// playbooks that resolve values with lookup('env', ...), which is evaluated
	// on the controller, not on the target. Each entry is re-wrapped as its own
	// secret, so values stay masked in logs.
	// Example: --env-secrets env://ANSIBLE_ENV
	// +optional
	envSecrets *dagger.Secret,
	// The Ansible version, defaults to defaultAnsibleVersion
	// +optional
	ansibleVersion string,
) (bool, error) {

	_, err := m.executePlaybooks(ctx, src, playbooks, requirements, inventory, parameters, vaultAppRoleID, vaultSecretID, vaultUrl, sshUser, sshPassword, envSecrets, ansibleVersion)
	if err != nil {
		return false, err
	}

	return true, nil
}

// ExecuteAndExport runs Ansible playbooks and exports specified files from the container.
// Returns a flat directory containing the exported files (using basenames).
func (m *Ansible) ExecuteAndExport(
	ctx context.Context,
	playbooks string,
	// Comma-separated list of file paths to export from the container
	exportPaths string,
	// +optional
	src *dagger.Directory,
	// +optional
	requirements *dagger.File,
	// +optional
	inventory *dagger.File,
	// Passed as one --extra-vars: space-separated key=value pairs, a JSON
	// object (typed, e.g. nested dicts/lists) or @file
	// +optional
	parameters string,
	// +optional
	vaultAppRoleID *dagger.Secret,
	// +optional
	vaultSecretID *dagger.Secret,
	// +optional
	vaultUrl *dagger.Secret,
	// +optional
	sshUser *dagger.Secret,
	// +optional
	sshPassword *dagger.Secret,
	// Extra environment variables for the Ansible container, as a secret in
	// dotenv format (NAME=value per line, # comments and blanks ignored). For
	// playbooks that resolve values with lookup('env', ...), which is evaluated
	// on the controller, not on the target. Each entry is re-wrapped as its own
	// secret, so values stay masked in logs.
	// Example: --env-secrets env://ANSIBLE_ENV
	// +optional
	envSecrets *dagger.Secret,
	// The Ansible version, defaults to defaultAnsibleVersion
	// +optional
	ansibleVersion string,
) (*dagger.Directory, error) {

	ctr, err := m.executePlaybooks(ctx, src, playbooks, requirements, inventory, parameters, vaultAppRoleID, vaultSecretID, vaultUrl, sshUser, sshPassword, envSecrets, ansibleVersion)
	if err != nil {
		return nil, err
	}

	// Extract files from the container into a flat directory
	exportDir := dag.Directory()

	paths := strings.Split(exportPaths, ",")
	for _, p := range paths {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}

		basename := filepath.Base(p)
		exportedFile := ctr.File(p)
		exportDir = exportDir.WithFile(basename, exportedFile)
	}

	return exportDir, nil
}
