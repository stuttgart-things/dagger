package main

import (
	"context"
	"dagger/argocd/internal/dagger"
	"errors"
	"fmt"
	"io"
	"path"
	"slices"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

// Destinations for the check of the names. The hosts cannot exist (RFC 2606).
const (
	probeServerA = "https://cluster-a.verify-catalog.invalid"
	probeServerB = "https://cluster-b.verify-catalog.invalid"
)

// parallelCharts limits how many charts are verified at the same time.
const parallelCharts = 8

type chart struct {
	dir  string // relative to the catalog
	name string // from Chart.yaml
}

// VerifyCatalog verifies all Helm charts of a catalog.
//
//   - All JSON schemas can be parsed.
//   - No two charts have the same name.
//   - Every chart passes helm lint and kubeconform, with the values of
//     ci/default-values.yaml if the chart has them.
//   - Every chart names its Applications differently for different clusters
//     (stuttgart-things/argocd#41).
//
// The error names all charts that failed.
func (m *Argocd) VerifyCatalog(
	ctx context.Context,
	// Directory with the charts, in any subdirectories
	src *dagger.Directory,
	// Schema locations for kubeconform. Default: those of the helm module
	// +optional
	schemaLocations []string,
	// Docker config.json for dependencies in private registries
	// +optional
	registrySecret *dagger.Secret,
	// Pattern for the names of the JSON schemas
	// +optional
	// +default="**/*.schema.json"
	schemaGlob string,
) (string, error) {
	schemas, err := dag.Linting().ValidateJSONSchema(ctx, src, dagger.LintingValidateJSONSchemaOpts{Glob: schemaGlob})
	if err != nil {
		return "", fmt.Errorf("JSON schemas: %w", err)
	}

	charts, err := discoverCharts(ctx, src)
	if err != nil {
		return "", err
	}
	if len(charts) == 0 {
		return "", errors.New("the catalog contains no Chart.yaml")
	}
	if err := uniqueNames(charts); err != nil {
		return "", err
	}

	reports := make([]string, len(charts))
	errs := make([]error, len(charts))
	slots := make(chan struct{}, parallelCharts)
	var wg sync.WaitGroup
	for i, c := range charts {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			reports[i], errs[i] = verifyChart(ctx, src, c, schemaLocations, registrySecret)
		})
	}
	wg.Wait()

	var failed []string
	for i, err := range errs {
		if err != nil {
			failed = append(failed, fmt.Sprintf("%s: %s%s", charts[i].dir, err, toolOutput(err)))
		}
	}
	if len(failed) > 0 {
		return "", fmt.Errorf("%d of %d charts failed:\n\n%s", len(failed), len(charts), strings.Join(failed, "\n\n"))
	}
	return fmt.Sprintf("%s\n%s\nall %d charts are valid\n", schemas, strings.Join(reports, "\n"), len(charts)), nil
}

func verifyChart(
	ctx context.Context,
	src *dagger.Directory,
	c chart,
	schemaLocations []string,
	registrySecret *dagger.Secret,
) (string, error) {
	dir := src.Directory(c.dir)

	lint, err := dag.Helm().Lint(ctx, dir, dagger.HelmLintOpts{RegistrySecret: registrySecret})
	if err != nil {
		return "", fmt.Errorf("helm lint: %w", err)
	}

	opts := dagger.HelmKubeconformOpts{SchemaLocations: schemaLocations, RegistrySecret: registrySecret}
	var values string
	const valuesPath = "ci/default-values.yaml"
	exists, err := dir.Exists(ctx, valuesPath)
	if err != nil {
		return "", err
	}
	if exists {
		opts.ValuesFile = dir.File(valuesPath)
		if values, err = opts.ValuesFile.Contents(ctx); err != nil {
			return "", err
		}
	}
	conform, err := dag.Helm().Kubeconform(ctx, dir, opts)
	if err != nil {
		return "", fmt.Errorf("kubeconform: %w", err)
	}

	var names [2][]string
	for i, server := range []string{probeServerA, probeServerB} {
		probe, err := withDestination(values, server)
		if err != nil {
			return "", fmt.Errorf("%s: %w", valuesPath, err)
		}
		manifests, err := dag.Helm().Render(ctx, dir, dagger.HelmRenderOpts{
			ValuesFile:     dag.Directory().WithNewFile("values.yaml", probe).File("values.yaml"),
			RegistrySecret: registrySecret,
		})
		if err != nil {
			return "", fmt.Errorf("helm template for %s: %w", server, err)
		}
		if names[i], err = applicationNames(manifests); err != nil {
			return "", fmt.Errorf("manifests for %s: %w", server, err)
		}
	}
	if shared := intersection(names[0], names[1]); len(shared) > 0 {
		return "", fmt.Errorf("these Applications have the same name for every destination.server, "+
			"so two clusters overwrite each other: %s", strings.Join(shared, ", "))
	}

	applications := "none"
	if len(names[0]) > 0 {
		applications = strings.Join(names[0], ", ")
	}
	return fmt.Sprintf("--- %s\n%s\n%s\nApplications: %s\n",
		c.dir, strings.TrimSpace(lint), strings.TrimSpace(conform), applications), nil
}

// toolOutput returns what a failed tool printed. The error itself only has the
// exit code.
func toolOutput(err error) string {
	var failed *dagger.ExecError
	if !errors.As(err, &failed) {
		return ""
	}
	output := strings.TrimSpace(failed.Stdout + "\n" + failed.Stderr)
	if output == "" {
		return ""
	}
	return "\n" + output
}

func discoverCharts(ctx context.Context, src *dagger.Directory) ([]chart, error) {
	paths, err := src.Glob(ctx, "**/Chart.yaml")
	if err != nil {
		return nil, err
	}
	slices.Sort(paths)

	charts := make([]chart, 0, len(paths))
	for _, p := range paths {
		content, err := src.File(p).Contents(ctx)
		if err != nil {
			return nil, err
		}
		var parsed struct {
			Name string `yaml:"name"`
		}
		if err := yaml.Unmarshal([]byte(content), &parsed); err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		if parsed.Name == "" {
			return nil, fmt.Errorf("%s has no name", p)
		}
		charts = append(charts, chart{dir: path.Dir(p), name: parsed.Name})
	}
	return charts, nil
}

func uniqueNames(charts []chart) error {
	dirs := map[string][]string{}
	for _, c := range charts {
		dirs[c.name] = append(dirs[c.name], c.dir)
	}
	var duplicates []string
	for name, used := range dirs {
		if len(used) > 1 {
			duplicates = append(duplicates, fmt.Sprintf("  %s: %s", name, strings.Join(used, ", ")))
		}
	}
	if len(duplicates) == 0 {
		return nil
	}
	slices.Sort(duplicates)
	return fmt.Errorf("charts with the same name:\n%s", strings.Join(duplicates, "\n"))
}

// withDestination returns values with destination.server set to server.
func withDestination(values, server string) (string, error) {
	root := map[string]any{}
	if err := yaml.Unmarshal([]byte(values), &root); err != nil {
		return "", err
	}
	if root == nil {
		root = map[string]any{}
	}
	destination, _ := root["destination"].(map[string]any)
	if destination == nil {
		destination = map[string]any{}
	}
	destination["server"] = server
	root["destination"] = destination

	content, err := yaml.Marshal(root)
	return string(content), err
}

// applicationNames returns the names of all Argo CD Applications.
func applicationNames(manifests string) ([]string, error) {
	var names []string
	decoder := yaml.NewDecoder(strings.NewReader(manifests))
	for {
		var doc struct {
			APIVersion string `yaml:"apiVersion"`
			Kind       string `yaml:"kind"`
			Metadata   struct {
				Name string `yaml:"name"`
			} `yaml:"metadata"`
		}
		err := decoder.Decode(&doc)
		if errors.Is(err, io.EOF) {
			slices.Sort(names)
			return names, nil
		}
		if err != nil {
			return nil, err
		}
		if doc.Kind == "Application" && strings.HasPrefix(doc.APIVersion, "argoproj.io/") && doc.Metadata.Name != "" {
			names = append(names, doc.Metadata.Name)
		}
	}
}

func intersection(a, b []string) []string {
	var both []string
	for _, name := range a {
		if slices.Contains(b, name) {
			both = append(both, name)
		}
	}
	return both
}
