// Gitlab works with projects, merge requests, pipelines and repositories on
// gitlab.com or a self-managed GitLab instance.
//
// Everything but cloning talks to the GitLab REST API directly. All functions
// read or change remote state, so their results are never cached.
package main

type Gitlab struct{}
