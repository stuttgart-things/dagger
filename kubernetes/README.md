# Kubernetes Dagger Module

> Needs Dagger CLI and engine **1.0 or later**. With 0.21, use a tag up to
> `v0.143.1`, see [Dagger version](../README.md#dagger-version).

A Dagger module for executing kubectl commands in a containerized environment with kubectl and helm pre-installed.

## Features

- Execute kubectl commands with custom operations and resource kinds
- Support for namespace filtering (specific namespace, all namespaces, or cluster-wide)
- Pipe kubectl output through additional shell commands
- Use custom kubeconfig files
- Apply and delete manifests from files, URLs and kustomize sources
- Every call reaches the cluster: results are never taken from the Dagger cache

## Examples

### Basic Operations

#### Check whether a resource exists

Returns `true` or `false`. It is an error if the cluster cannot answer.

```bash
dagger call -m kubernetes check-resource-status \
--kind="secret" \
--name="pat" \
--namespace="crossplane-system" \
--kube-config file:///home/sthings/.kube/ana-dev \
--progress plain -vv
```

#### Store a kubeconfig as a secret on a cluster

```bash
# USECASE = CROSSPLANE
dagger call -m kubernetes create-kubeconfig-secret \
--namespace crossplane-system \
--secret-name dev \
--to-be-created-kubeconfig-secret file:///home/sthings/.kube/kind-dev \
--kube-config-cluster file:///home/sthings/.kube/xplane
```

#### Get all pods across all namespaces
```bash
dagger call -m kubernetes command \
  --operation get \
  --resource-kind pods \
  --namespace ALL \
  --kube-config file://~/.kube/config \
  --progress plain -vv
```

#### Get pods in a specific namespace
```bash
dagger call -m kubernetes command \
  --operation get \
  --resource-kind pods \
  --namespace default \
  --kube-config file://~/.kube/config \
  --progress plain -vv
```

#### Get cluster-wide resources (nodes, persistent volumes, etc.)
```bash
dagger call -m kubernetes command \
  --operation get \
  --resource-kind nodes \
  --kube-config file://~/.kube/config \
  --progress plain -vv
```

#### Apply kustomize resources

```bash
dagger call -m kubernetes kubectl \
  --operation apply \
  --kustomize-source https://github.com/stuttgart-things/helm/infra/crds/cilium \
  --server-side=true \
  --namespace kube-system \
  --kube-config file://~/.kube/config -vv
```

```bash
# ServerSide Apply
dagger call -m kubernetes kubectl \
--operation apply \
--kustomize-source https://github.com/stuttgart-things/helm/infra/crds/cert-manager \
--server-side=true \
--kube-config file://~/.kube/ana-config -vv
```

### Filtering with Additional Commands

#### Find pods with "ingress" in the name
```bash
dagger call -m kubernetes command \
  --operation get \
  --resource-kind pods \
  --namespace ALL \
  --additional-command="grep ingress" \
  --kube-config file://~/.kube/demo-infra \
  --progress plain
```

#### Count running pods across all namespaces
```bash
dagger call -m kubernetes command \
  --operation get \
  --resource-kind pods \
  --namespace ALL \
  --additional-command="grep -c Running" \
  --kube-config file://~/.kube/config \
  --progress plain
```

#### Get pods and format output with awk
```bash
dagger call -m kubernetes command \
  --operation get \
  --resource-kind pods \
  --namespace ALL \
  --additional-command="awk '{print \$2, \$4}'" \
  --kube-config file://~/.kube/config \
  --progress plain
```

### Resource Management

#### Describe a specific deployment
```bash
dagger call -m kubernetes command \
  --operation describe \
  --resource-kind deployment/nginx \
  --namespace production \
  --kube-config file://~/.kube/config \
  --progress plain
```

#### Get the names of all services with jq
```bash
dagger call -m kubernetes command \
  --operation get \
  --resource-kind "services -o json" \
  --namespace default \
  --additional-command="jq -r '.items[].metadata.name'" \
  --kube-config file://~/.kube/config \
  --progress plain
```

#### List all deployments with specific labels
```bash
dagger call -m kubernetes command \
  --operation get \
  --resource-kind deployments \
  --namespace ALL \
  --additional-command="grep app=frontend" \
  --kube-config file://~/.kube/config \
  --progress plain
```

### Troubleshooting

#### Get events in a namespace
```bash
dagger call -m kubernetes command \
  --operation get \
  --resource-kind events \
  --namespace kube-system \
  --additional-command="tail -20" \
  --kube-config file://~/.kube/config \
  --progress plain
```

#### Check pod logs (using describe to see pod details)
```bash
dagger call -m kubernetes command \
  --operation describe \
  --resource-kind pod/my-pod-name \
  --namespace default \
  --kube-config file://~/.kube/config \
  --progress plain
```

#### Find pods that are not running
```bash
dagger call -m kubernetes command \
  --operation get \
  --resource-kind pods \
  --namespace ALL \
  --additional-command="grep -v Running | grep -v Completed" \
  --kube-config file://~/.kube/config \
  --progress plain
```

### Advanced Usage

#### Get resource usage with top
```bash
dagger call -m kubernetes command \
  --operation top \
  --resource-kind pods \
  --namespace ALL \
  --kube-config file://~/.kube/config \
  --progress plain
```

#### List custom resources
```bash
dagger call -m kubernetes command \
  --operation get \
  --resource-kind crd \
  --kube-config file://~/.kube/config \
  --progress plain
```

#### Search for specific configuration in configmaps
```bash
dagger call -m kubernetes command \
  --operation get \
  --resource-kind configmaps \
  --namespace default \
  --additional-command="grep -A 5 'key-name'" \
  --kube-config file://~/.kube/config \
  --progress plain
```

## Parameters

- **operation**: kubectl operation (default: "get")
  - Examples: get, describe, top, explain, api-resources
- **resource-kind**: Kubernetes resource type (default: "pods"), can be followed by further arguments, e.g. `"secret my-secret -o json"`
  - Examples: pods, deployments, services, nodes, configmaps, secrets, ingresses
- **namespace**: Target namespace
  - Empty: cluster-wide resources
  - Specific namespace: `--namespace default`
  - All namespaces: `--namespace ALL` (or `all`, `*`)
- **kube-config**: Path to kubeconfig file
  - Local file: `file://~/.kube/config`
  - Environment variable: `env://KUBECONFIG_CONTENT`
- **additional-command**: Optional shell command to pipe kubectl output through
  - Examples: grep, awk, jq, sed, tail, head, wc
  - No match is not an error, a filter that fails is one
- **ignore-errors**: Return the output and the error message instead of failing

## Notes

- `command` fails if kubectl fails, e.g. for a missing resource. Use `--ignore-errors` to get the message as output instead
- The image is `alpine/k8s` with kubectl, helm, git, curl, jq and yq. `--kubectl-version` selects another tag: kubectl supports clusters that are at most one minor version older or newer
- The kubeconfig is mounted as a Dagger secret

## Testing

```bash
task test-kubernetes   # starts a throwaway k3s container

# with a cluster of your own; only writes to the namespace dagger-smoke
SMOKE_KUBECONFIG=<path> task test-kubernetes
```
