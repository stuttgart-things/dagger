// Linting checks YAML, Markdown and JSON schema files, scans for secrets and
// runs pre-commit hooks.
//
// Findings are returned as a report. A linter that could not run is an error:
// its report would look clean.
package main

type Linting struct{}
