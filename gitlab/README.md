# GitLab Dagger Module

> Needs Dagger CLI and engine **1.0 or later**. With 0.21, use a tag up to
> `v0.143.1`, see [Dagger version](../README.md#dagger-version).

This module provides Dagger functions for GitLab API operations including project management, merge request handling, and repository cloning.

## Features

- ✅ Project ID resolution by name and group
- ✅ Merge request management and operations
- ✅ Repository cloning with authentication
- ✅ File change tracking and analysis
- ✅ Project listing by group
- ✅ Merge request state management

## Prerequisites

- Dagger CLI 1.0 or later
- Docker runtime available
- GitLab API token: scope `read_api` for reading, `read_repository` for
  cloning, `api` for `update-merge-request-state`. For public projects an empty
  value is enough (`GITLAB_TOKEN= dagger call …`).

`--project-id`, `--repository` and `--group-path` take a path
(`group/project`); `--project-id` also takes the numeric ID.

`list-merge-request-changes` needs GitLab 15.7 or later.

Results are never cached: every call asks GitLab again.

## Quick Start

### Get Project ID

```bash
# Find project ID by name and group
dagger call -m gitlab get-project-id \
  --token env://GITLAB_TOKEN \
  --server gitlab.com \
  --project-name "docs" \
  --group-path "Lab/stuttgart-things/idp"
```

### List Projects

```bash
# List all projects in a group
dagger call -m gitlab list-projects \
  --server gitlab.com \
  --token env://GITLAB_TOKEN \
  --group-path "Lab/stuttgart-things" \
  --progress plain
```

### Clone Repository

```bash
# Clone GitLab repository
dagger call -m gitlab clone-with-token \
  --repo-url https://gitlab.com/Lab/stuttgart-things/idp/docs.git \
  --token env://GITLAB_TOKEN \
  --branch main \
  export --path /tmp/repo
```

### Test Module

```bash
# Run comprehensive tests
task test-gitlab            # runs tests/smoke/gitlab.sh
task test-gitlab-instance   # reads projects from your own instance
```

## API Reference

### Project Operations

```bash
# Get project ID
dagger call -m gitlab get-project-id \
  --token env://GITLAB_TOKEN \
  --server gitlab.com \
  --project-name "myproject" \
  --group-path "mygroup/subgroup"

# List group projects
dagger call -m gitlab list-projects \
  --server gitlab.com \
  --token env://GITLAB_TOKEN \
  --group-path "mygroup/subgroup"
```

### Merge Request Operations

```bash
# List merge requests
dagger call -m gitlab list-merge-requests \
  --token env://GITLAB_TOKEN \
  --server gitlab.com \
  --project-id 14160 \
  --progress plain

# Only open merge requests
dagger call -m gitlab list-merge-requests \
  --token env://GITLAB_TOKEN \
  --server gitlab.com \
  --project-id group/project \
  --state opened

# Get specific merge request ID
dagger call -m gitlab get-merge-request-id \
  --token env://GITLAB_TOKEN \
  --server gitlab.com \
  --project-id 14466 \
  --merge-request-title "Feature: Add new functionality" \
  --progress plain

# List changes in merge request
dagger call -m gitlab list-merge-request-changes \
  --token env://GITLAB_TOKEN \
  --server gitlab.com \
  --project-id 14466 \
  --merge-request-id 1 \
  --progress plain

# Update merge request state
dagger call -m gitlab update-merge-request-state \
  --server gitlab.com \
  --token env://GITLAB_TOKEN \
  --merge-request-id 1 \
  --project-id 14466 \
  --action merge \
  --progress plain
```

### File Analysis

```bash
# Return the content of all files a merge request changes; deleted files are only named
dagger call -m gitlab print-merge-request-file-changes \
  --repo-url https://gitlab.com/group/project.git \
  --server gitlab.com \
  --token env://GITLAB_TOKEN \
  --merge-request-id 1 \
  --project-id 14466 \
  --branch "feature-branch" \
  --progress plain
```

### Repository Cloning

```bash
dagger call -m gitlab clone-with-token \
  --repo-url https://gitlab.com/group/project.git \
  --token env://GITLAB_TOKEN \
  --branch main \
  export --path /tmp/repo
```

### Pipeline Operations

```bash
# List pipelines for a project
dagger call -m gitlab list-gitlab-pipelines \
  --repository="group/project" \
  --token=env://GITLAB_TOKEN

# List pipelines on a custom GitLab instance
dagger call -m gitlab list-gitlab-pipelines \
  --repository="group/subgroup/project" \
  --token=env://GITLAB_TOKEN \
  --gitlab-host="gitlab.example.com"

# Filter by branch and status, newest 5 (default 30, at most 100)
dagger call -m gitlab list-gitlab-pipelines \
  --repository="group/project" \
  --token=env://GITLAB_TOKEN \
  --ref="main" \
  --status="success" \
  --limit=5

# Wait for a pipeline to complete. A failed pipeline is no error: check "status"
dagger call -m gitlab wait-for-gitlab-pipeline \
  --repository="group/project" \
  --pipeline-id="123456" \
  --token=env://GITLAB_TOKEN

# Wait with custom interval and timeout
dagger call -m gitlab wait-for-gitlab-pipeline \
  --repository="group/project" \
  --pipeline-id="123456" \
  --token=env://GITLAB_TOKEN \
  --gitlab-host="gitlab.example.com" \
  --interval=15 \
  --timeout=900
```

## Examples

See the [main README](../README.md#gitlab) for detailed usage examples.

## Testing

```bash
task test-gitlab            # runs tests/smoke/gitlab.sh
task test-gitlab-instance   # reads projects from your own instance
```

## Resources

- [GitLab API Documentation](https://docs.gitlab.com/ee/api/)
- [GitLab Authentication](https://docs.gitlab.com/ee/api/#authentication)
