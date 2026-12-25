// Git clones GitHub repositories, manages branches, commits files, opens
// issues and pull requests, and watches workflow runs.
//
// All functions read or change remote state, so nothing is cached: a cached
// call would report success without doing anything.
package main

type Git struct{}
