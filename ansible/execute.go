package main

import (
	"context"
	"dagger/ansible/internal/dagger"
	"fmt"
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

	playbookList := splitList(playbooks)
	if len(playbookList) == 0 {
		return nil, fmt.Errorf("no playbook given")
	}

	// The working directory is set without src too, the inventory is in there.
	// An ansible.cfg in src replaces the one of the container, the variable wins
	// over both.
	ansible := m.container(ansibleVersion).
		WithWorkdir(workDir).
		WithEnvVariable("ANSIBLE_HOST_KEY_CHECKING", "False")

	if src != nil {
		ansible = ansible.WithDirectory(workDir, src)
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

		variables, err := parseDotenv(dotenv)
		if err != nil {
			return nil, err
		}

		for _, variable := range variables {
			// Re-wrap as its own secret so the value stays masked downstream.
			ansible = ansible.WithSecretVariable(variable.name, dag.SetSecret(variable.name, variable.value))
		}
	}

	// MOUNT AND INSTALL REQUIREMENTS
	if requirements != nil {
		reqPath := workDir + "/requirements.yml"
		ansible = withGalaxy(ansible.WithMountedFile(reqPath, requirements), "install", "-r", reqPath)
	}

	// MOUNT INVENTORY
	if inventory != nil {
		ansible = ansible.WithMountedFile(workDir+"/inventory", inventory)
	}

	// A playbook changes hosts outside of the container, so it has to run on
	// every call, also with the same input. See #463.
	ansible = uncached(ansible)

	// RUN EACH PLAYBOOK
	for _, playbook := range playbookList {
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

// Execute runs Ansible playbooks. They run on every call, also with the same
// input. Collections and roles from requirements are installed once for the
// same file.
// +cache="never"
func (m *Ansible) Execute(
	ctx context.Context,
	// +optional
	src *dagger.Directory,
	// Comma-separated list of playbooks: paths in src, or names of playbooks in
	// a collection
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
// Returns a flat directory containing the exported files (using basenames). The
// playbooks run on every call.
// +cache="session"
func (m *Ansible) ExecuteAndExport(
	ctx context.Context,
	// Comma-separated list of playbooks: paths in src, or names of playbooks in
	// a collection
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

	exports, err := exportNames(exportPaths)
	if err != nil {
		return nil, err
	}

	ctr, err := m.executePlaybooks(ctx, src, playbooks, requirements, inventory, parameters, vaultAppRoleID, vaultSecretID, vaultUrl, sshUser, sshPassword, envSecrets, ansibleVersion)
	if err != nil {
		return nil, err
	}

	// Extract files from the container into a flat directory
	exportDir := dag.Directory()

	for _, export := range exports {
		exportDir = exportDir.WithFile(export.name, ctr.File(export.value))
	}

	return exportDir, nil
}
