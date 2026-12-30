package main

import (
	"context"
	"fmt"
	"strings"

	"dagger/terraform/internal/dagger"
)

// Execute runs terraform init and then the operation. It runs on every call, also
// with the same input: the state and the real world may have changed. Returns
// the directory with everything Terraform wrote, e.g. a local state.
//
// A local state is lost when an apply fails halfway, as a failed call returns
// nothing. Use a remote backend for anything that matters.
// +cache="session"
func (m *Terraform) Execute(
	ctx context.Context,
	// Directory with the Terraform code
	terraformDir *dagger.Directory,
	// init, plan, apply or destroy
	// +optional
	// +default="apply"
	operation string,
	// +optional
	// Comma-separated, e.g. "name=patrick,food=schnitzel". They show up in logs
	// and a value cannot contain a comma, secretJsonVariables has neither limit
	variables string,
	// AWS S3/MinIO credentials
	// +optional
	awsAccessKeyID *dagger.Secret,
	// +optional
	awsSecretAccessKey *dagger.Secret,
	// Variables as a JSON file, mounted as terraform.tfvars.json
	// +optional
	secretJsonVariables *dagger.Secret,
	// Role ID of a Vault AppRole, as VAULT_ROLE_ID
	// +optional
	vaultRoleID *dagger.Secret,
	// Secret ID of a Vault AppRole, as VAULT_SECRET_ID
	// +optional
	vaultSecretID *dagger.Secret,
	// Vault token, as VAULT_TOKEN
	// +optional
	vaultToken *dagger.Secret,
	// Vault address (e.g. "https://vault.example.com")
	// +optional
	vaultAddr string,
	// Kubeconfig secret for Kubernetes backend access
	// +optional
	kubeConfig *dagger.Secret,
	// Path to mount the kubeconfig inside the container (must match backend config_path)
	// +optional
	// +default="/root/.kube/config"
	kubeConfigPath string,
	// A resolv.conf to use instead of the engine's resolver, e.g. the caller's
	// own split-DNS servers for a lab zone the engine cannot resolve. Covers a
	// whole zone, where bindService pins a single name. Not together with
	// bindService: the alias is answered by the engine's resolver, which this
	// replaces.
	// +optional
	resolvConf *dagger.File,
	// Run terraform output --json after the operation and write result to output.json
	// +optional
	exportTfOutput bool,
	// Resource addresses to limit apply/destroy to, comma-separated, one
	// -target each (e.g. 'vault_kv_secret_v2.this["kv/a"],null_resource.b').
	// Use it when the configuration manages more than the caller owns: an
	// untargeted apply would also plan everything the caller's inputs omit.
	// +optional
	targets string,
	// Apply only if the plan deletes nothing. Plans to a file, aborts if any
	// resource change contains "delete" (a replace does too), then applies
	// exactly that plan -- not a fresh one that could differ. apply only.
	// +optional
	refuseDestroy bool,
	// A service to bind under bindServiceAlias -- from the CLI
	// `tcp://<ip>:<port>`, which the caller's host forwards. Pins a hostname
	// to an address while TLS and SNI still see the real name. For names the
	// engine's resolver cannot answer reliably, e.g. a lab zone without
	// public NS. (/etc/hosts is read-only inside a Dagger exec.)
	// +optional
	bindService *dagger.Service,
	// Hostname bindService is reachable under, e.g. the host in VAULT_ADDR.
	// +optional
	bindServiceAlias string,
	// Files placed next to the Terraform code, each under its base name, for
	// a provider that wants a file at "${path.module}/<name>" (e.g. a CA
	// bundle) without copying it into terraformDir. A name already in
	// terraformDir is an error, never overwritten. They are not part of the
	// returned directory.
	// +optional
	extraFiles []*dagger.File,
	// PEM CA certificates ADDED to the system trust bundle (not replacing
	// it), for providers talking to an endpoint signed by a private CA, e.g.
	// a lab ZITADEL. The registry stays reachable for init.
	// +optional
	caCerts []*dagger.File,
) (*dagger.Directory, error) {
	if operation == "" {
		operation = "init"
	}
	if (bindService == nil) != (bindServiceAlias == "") {
		return nil, fmt.Errorf("bindService and bindServiceAlias go together")
	}
	if resolvConf != nil && bindService != nil {
		return nil, fmt.Errorf("resolvConf and bindService are exclusive: the bind alias needs the engine's resolver")
	}
	if refuseDestroy && operation != "apply" {
		return nil, fmt.Errorf("refuseDestroy only applies to operation apply, got %q", operation)
	}

	// GET THE BASE CONTAINER WITH TERRAFORM
	ctr := m.container()

	// INJECT AWS SECRETS AS ENVIRONMENT VARIABLES FOR S3 BACKEND
	if awsAccessKeyID != nil { // pragma: allowlist secret
		ctr = ctr.WithSecretVariable("AWS_ACCESS_KEY_ID", awsAccessKeyID)
	}
	if awsSecretAccessKey != nil { // pragma: allowlist secret
		ctr = ctr.WithSecretVariable("AWS_SECRET_ACCESS_KEY", awsSecretAccessKey)
	}

	// INJECT VAULT SECRETS AS ENVIRONMENT VARIABLES
	if vaultRoleID != nil {
		ctr = ctr.WithSecretVariable("VAULT_ROLE_ID", vaultRoleID)
	}
	if vaultSecretID != nil { // pragma: allowlist secret
		ctr = ctr.WithSecretVariable("VAULT_SECRET_ID", vaultSecretID)
	}
	if vaultToken != nil {
		ctr = ctr.WithSecretVariable("VAULT_TOKEN", vaultToken)
	}
	if vaultAddr != "" {
		ctr = ctr.WithEnvVariable("VAULT_ADDR", vaultAddr)
	}

	// TRUST THE CALLER'S CAS NEXT TO THE SYSTEM ROOTS
	ctr = withCACerts(ctr, caCerts)

	// REPLACE THE ENGINE'S RESOLVER
	if resolvConf != nil {
		ctr = ctr.WithMountedFile("/etc/resolv.conf", resolvConf)
	}

	// MOUNT KUBECONFIG FOR KUBERNETES BACKEND
	if kubeConfig != nil {
		ctr = ctr.WithMountedSecret(kubeConfigPath, kubeConfig)
	}

	// PIN A HOSTNAME TO THE CALLER'S SERVICE
	if bindService != nil {
		ctr = ctr.WithServiceBinding(bindServiceAlias, bindService)
	}

	workDir := "/src"
	ctr = ctr.WithDirectory(workDir, terraformDir).
		WithWorkdir(workDir).
		WithEnvVariable("VAULT_SKIP_VERIFY", "TRUE")

	// PLACE THE CALLER'S EXTRA FILES NEXT TO THE CODE
	reserved := []string{}
	if secretJsonVariables != nil { // pragma: allowlist secret
		reserved = append(reserved, "terraform.tfvars.json")
	}
	ctr, extraNames, err := withExtraFiles(ctx, ctr, workDir, terraformDir, extraFiles, reserved...)
	if err != nil {
		return nil, err
	}

	// Everything after this line runs on every call, init too: -upgrade is
	// meant to fetch the newest modules and providers. See #463.
	ctr = uncached(ctr)

	// ALWAYS RUN INIT FIRST WITH --UPGRADE
	ctr = ctr.WithExec([]string{"terraform", "init", "-upgrade", "-input=false", "-no-color"})

	targetArgs := []string{}
	for _, t := range strings.Split(targets, ",") {
		if t = strings.TrimSpace(t); t != "" {
			targetArgs = append(targetArgs, "-target="+t)
		}
	}

	// PARSE VARIABLES STRING INTO -VAR ARGUMENTS
	varArgs := []string{}
	if variables != "" {
		pairs := strings.Split(variables, ",")
		for _, pair := range pairs {
			pair = strings.TrimSpace(pair)
			if pair == "" {
				continue
			}
			varArgs = append(varArgs, "-var", pair)
		}
	}

	if secretJsonVariables != nil { // pragma: allowlist secret
		// MOUNT THE SECRET VARIABLES AS A FILE
		ctr = ctr.WithMountedSecret(workDir+"/terraform.tfvars.json", secretJsonVariables)
	}

	switch operation {
	case "init":
		// Nothing more to do
	case "plan":
		// THE PLAN FOR REVIEW: plan.txt (what `terraform show` prints,
		// sensitive values redacted) and plan-summary.json with the counts
		// `terraform plan` reports (add = create incl. the create half of a
		// replace, change = update, destroy = delete incl. the delete half of
		// a replace) plus every changed address. The binary plan and its JSON
		// hold values, so neither is handed back.
		ctr = ctr.WithExec(append(append([]string{
			"terraform", "plan", "-out=tfplan", "-input=false", "-no-color"},
			varArgs...), targetArgs...))
		ctr = ctr.WithExec([]string{"sh", "-c", `set -eu
trap 'rm -f tfplan tfplan.json' EXIT
terraform show -no-color tfplan > plan.txt
terraform show -json tfplan > tfplan.json
jq '[.resource_changes[]? | select(.change.actions != ["no-op"] and .change.actions != ["read"])] as $c | {
  add:     ([$c[] | select(.change.actions | index("create"))] | length),
  change:  ([$c[] | select(.change.actions == ["update"])] | length),
  destroy: ([$c[] | select(.change.actions | index("delete"))] | length),
  resources: [$c[] | {address, actions: (.change.actions | join("+"))}]
}' tfplan.json > plan-summary.json`})
	case "apply":
		if refuseDestroy {
			ctr = ctr.WithExec(append(append([]string{
				"terraform", "plan", "-out=tfplan", "-input=false", "-no-color"},
				varArgs...), targetArgs...))
			// THE PLAN FILES HOLD VALUES, SO THEY ARE REMOVED ON BOTH PATHS
			ctr = ctr.WithExec([]string{"sh", "-c", `set -eu
terraform show -json tfplan > tfplan.json
deletes=$(jq -r '.resource_changes[]? | select(.change.actions | index("delete")) | "\(.address) \(.change.actions | join("+"))"' tfplan.json)
if [ -n "$deletes" ]; then
  rm -f tfplan tfplan.json
  echo "REFUSING TO APPLY: the plan deletes or replaces:" >&2
  echo "$deletes" >&2
  exit 1
fi`})
			ctr = ctr.WithExec([]string{"terraform", "apply", "-input=false", "-no-color", "tfplan"}).
				WithExec([]string{"rm", "-f", "tfplan", "tfplan.json"})
		} else {
			ctr = ctr.WithExec(append(append([]string{
				"terraform",
				"apply",
				"-auto-approve",
				"-input=false",
				"-no-color"},
				varArgs...,
			), targetArgs...))
		}
	case "destroy":
		ctr = ctr.WithExec(append(append([]string{
			"terraform",
			"destroy",
			"-auto-approve",
			"-input=false",
			"-no-color"},
			varArgs...,
		), targetArgs...))
	default:
		return nil, fmt.Errorf("unsupported terraform operation: %s", operation)
	}

	if exportTfOutput {
		ctr = ctr.WithExec([]string{"sh", "-c", "terraform output --json > output.json"})
	}

	// Run here, not when the caller reads the directory, so an error is the
	// error of this call.
	ctr, err = ctr.Sync(ctx)
	if err != nil {
		return nil, fmt.Errorf("terraform %s failed: %w", operation, err)
	}

	return ctr.Directory(workDir).WithoutFiles(extraNames), nil
}
