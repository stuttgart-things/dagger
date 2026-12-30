package main

import (
	"context"
	"dagger/packer/internal/dagger"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// vcenter returns a container with govc and the login. Commands in it never
// come from the cache.
func (m *Packer) vcenter(url, username, password *dagger.Secret, datacenter string) *dagger.Container {
	ctr := dag.Container().
		From("vmware/govc:"+govcVersion).
		WithSecretVariable("GOVC_URL", url).
		WithSecretVariable("GOVC_USERNAME", username).
		WithSecretVariable("GOVC_PASSWORD", password).
		WithEnvVariable("GOVC_INSECURE", "true").
		WithEnvVariable("CACHE_BUSTER", time.Now().String())
	if datacenter != "" {
		ctr = ctr.WithEnvVariable("GOVC_DATACENTER", datacenter)
	}
	return ctr
}

// Vcenteroperation moves, renames or deletes a VM or template in vCenter.
//
// +cache="never"
func (m *Packer) Vcenteroperation(
	ctx context.Context,
	// What to do: move, rename or delete. Deleting something that does not
	// exist is not an error
	// +optional
	operation string,
	// Path of the VM or template, e.g. /Datacenter/vm/folder/name
	// +optional
	source string,
	// For move the folder, for rename the new name, for delete nothing
	// +optional
	target string,
	// URL of vCenter
	vcenter *dagger.Secret,
	// User for vCenter
	username *dagger.Secret,
	// Password for vCenter
	password *dagger.Secret,
) error {
	args, err := govcArgs(operation, source, target)
	if err != nil {
		return err
	}
	ctr := m.vcenter(vcenter, username, password, "")
	if operation == "delete" {
		out, err := ctr.WithExec([]string{"/govc", "vm.info", "-json", source}).Stdout(ctx)
		if err != nil {
			return fmt.Errorf("look for %s: %w", source, err)
		}
		var found struct {
			VirtualMachines []json.RawMessage `json:"virtualMachines"`
		}
		if err := json.Unmarshal([]byte(out), &found); err != nil {
			return fmt.Errorf("look for %s: %w", source, err)
		}
		if len(found.VirtualMachines) == 0 {
			fmt.Printf("%s does not exist, nothing to delete\n", source)
			return nil
		}
	}
	if _, err := ctr.WithExec(args).Sync(ctx); err != nil {
		return fmt.Errorf("%s of %s failed: %w", operation, source, err)
	}
	return nil
}

// govcArgs returns the command for an operation.
func govcArgs(operation, source, target string) ([]string, error) {
	if source == "" {
		return nil, errors.New("--source is needed")
	}
	switch operation {
	case "move", "rename":
		if target == "" {
			return nil, fmt.Errorf("--target is needed for %s", operation)
		}
		if operation == "move" {
			return []string{"/govc", "object.mv", source, target}, nil
		}
		return []string{"/govc", "vm.change", "-vm", source, "-name", target}, nil
	case "delete":
		// Older callers say what it is. It makes no difference.
		if target != "" && target != "template" && target != "vm" {
			return nil, fmt.Errorf("--target %s is not supported for delete", target)
		}
		return []string{"/govc", "vm.destroy", source}, nil
	}
	return nil, fmt.Errorf("unsupported operation %q, use move, rename or delete", operation)
}

// CheckDatastores returns a file with the datastores, their size and free space.
//
// +cache="session"
func (m *Packer) CheckDatastores(
	ctx context.Context,
	// URL of vCenter
	vcenter *dagger.Secret,
	// User for vCenter
	username *dagger.Secret,
	// Password for vCenter
	password *dagger.Secret,
	// Datacenter, needed if there are several
	// +optional
	datacenter string,
) (*dagger.File, error) {
	return m.report(ctx, m.vcenter(vcenter, username, password, datacenter), "datastore-info.txt", "datastore.info")
}

// CheckNetworks returns a file with the networks and their types.
//
// +cache="session"
func (m *Packer) CheckNetworks(
	ctx context.Context,
	// URL of vCenter
	vcenter *dagger.Secret,
	// User for vCenter
	username *dagger.Secret,
	// Password for vCenter
	password *dagger.Secret,
	// Datacenter, by default all
	// +optional
	datacenter string,
) (*dagger.File, error) {
	root := "/"
	if datacenter != "" {
		root = "."
	}
	return m.report(ctx, m.vcenter(vcenter, username, password, datacenter),
		"network-info.txt", "find", "-l", root, "-type", "n")
}

// report returns the output of govc as a file, and prints it.
func (m *Packer) report(ctx context.Context, ctr *dagger.Container, name string, args ...string) (*dagger.File, error) {
	out, err := ctr.WithExec(append([]string{"/govc"}, args...)).Stdout(ctx)
	if err != nil {
		return nil, fmt.Errorf("govc %s: %w", args[0], err)
	}
	fmt.Println(out)
	return dag.File(name, out), nil
}
