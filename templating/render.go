package main

import (
	"context"
	"dagger/templating/internal/dagger"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"text/template"
	"time"

	"github.com/Masterminds/sprig/v3"
	"gopkg.in/yaml.v3"
)

// httpClient has a timeout, because the default one waits forever.
var httpClient = &http.Client{Timeout: time.Minute}

// renderFiles renders the templates of a list separated by commas.
func renderFiles(ctx context.Context, src *dagger.Directory, templates string, data map[string]any, strict bool) (*dagger.Directory, error) {
	output := dag.Directory()
	sources := map[string]string{}
	for file := range strings.SplitSeq(templates, ",") {
		if file = strings.TrimSpace(file); file == "" {
			continue
		}
		name := strings.TrimSuffix(fileName(file), ".tmpl")
		if other, ok := sources[name]; ok {
			return nil, fmt.Errorf("%s and %s would both be written to %s", other, file, name)
		}
		sources[name] = file
		content, err := read(ctx, src, file)
		if err != nil {
			return nil, err
		}
		rendered, err := render(file, content, data, strict)
		if err != nil {
			return nil, err
		}
		output = output.WithNewFile(name, rendered)
	}
	if len(sources) == 0 {
		return nil, errors.New("no templates given")
	}
	return output, nil
}

func render(name, content string, data map[string]any, strict bool) (string, error) {
	missing := "missingkey=default"
	if strict {
		missing = "missingkey=error"
	}
	tmpl, err := template.New(name).Funcs(sprig.TxtFuncMap()).Option(missing).Parse(content)
	if err != nil {
		return "", err
	}
	var rendered strings.Builder
	if err := tmpl.Execute(&rendered, data); err != nil {
		return "", err
	}
	return rendered.String(), nil
}

// fileName returns the path of a local file, and the last part of a URL
// without its query.
func fileName(file string) string {
	if u, err := url.Parse(file); err == nil && u.Host != "" {
		return path.Base(u.Path)
	}
	return file
}

func read(ctx context.Context, src *dagger.Directory, file string) (string, error) {
	switch {
	case strings.HasPrefix(file, "https://"):
		return retry(ctx, file, func() (string, error) { return download(ctx, file) })
	case strings.HasPrefix(file, "http://"):
		return "", fmt.Errorf("%s: only https:// is supported", file)
	case src == nil:
		return "", fmt.Errorf("--src is needed for the local file %s", file)
	}
	content, err := src.File(file).Contents(ctx)
	if err != nil {
		return "", fmt.Errorf("%s could not be read: %w", file, err)
	}
	return content, nil
}

func download(ctx context.Context, address string) (string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return "", err
	}
	response, err := httpClient.Do(request)
	if err != nil {
		return "", err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s: HTTP %d", address, response.StatusCode)
	}
	body, err := io.ReadAll(response.Body)
	return string(body), err
}

// parseVariables parses key=value pairs separated by commas, or a JSON object.
func parseVariables(variables string) (map[string]any, error) {
	if strings.HasPrefix(strings.TrimSpace(variables), "{") {
		data, err := parseData(variables)
		if err != nil {
			return nil, fmt.Errorf("variables: %w", err)
		}
		return data, nil
	}
	data := map[string]any{}
	for pair := range strings.SplitSeq(variables, ",") {
		if pair = strings.TrimSpace(pair); pair == "" {
			continue
		}
		key, value, ok := strings.Cut(pair, "=")
		if !ok {
			return nil, fmt.Errorf("invalid variable %q, expected key=value. Use a JSON object for values with commas", pair)
		}
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		switch value {
		case "true", "false":
			data[key] = value == "true"
		default:
			data[key] = value
		}
	}
	return data, nil
}

// parseData parses a JSON or YAML object. JSON is tried first, because YAML
// does not know all of its escapes.
func parseData(content string) (map[string]any, error) {
	data := map[string]any{}
	decoder := json.NewDecoder(strings.NewReader(content))
	decoder.UseNumber()
	if decoder.Decode(&data) == nil && !decoder.More() && data != nil {
		return numbers(data).(map[string]any), nil
	}
	data = map[string]any{}
	if err := yaml.Unmarshal([]byte(content), &data); err != nil {
		return nil, err
	}
	if data == nil {
		data = map[string]any{}
	}
	return data, nil
}

// numbers replaces the numbers of JSON with int or float64, as YAML has them.
// Only with float64, 1000000 would be rendered as 1e+06.
func numbers(value any) any {
	switch v := value.(type) {
	case map[string]any:
		for key := range v {
			v[key] = numbers(v[key])
		}
	case []any:
		for i := range v {
			v[i] = numbers(v[i])
		}
	case json.Number:
		if i, err := v.Int64(); err == nil {
			return int(i)
		}
		if f, err := v.Float64(); err == nil {
			return f
		}
		return v.String()
	}
	return value
}
