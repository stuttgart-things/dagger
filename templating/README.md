# templating

> Needs Dagger CLI and engine **1.0 or later**. With 0.21, use a tag up to
> `v0.143.1`, see [Dagger version](../README.md#dagger-version).

Renders [Go templates](https://pkg.go.dev/text/template) with variables from
YAML, JSON or the command line. All functions of
[sprig](https://masterminds.github.io/sprig/) are available.

| Function | |
|---|---|
| `render` | render files with `--variables` and `--variables-file` |
| `render-from-file` | render files with a data file |
| `render-inline` | render a template given as text |

## Files

```bash
dagger call -m templating render \
  --src tests/templating \
  --templates "deployment.yaml.tmpl,service.yaml.tmpl" \
  --variables-file example-vars.yaml \
  --variables "appName=myapp,image=nginx" \
  export --path /tmp/rendered
```

The results have the names of the templates without `.tmpl`.

`--variables` override the file. `true` and `false` are booleans, everything
else is text. A JSON object keeps the types and allows commas:

```bash
--variables '{"hosts": "a,b", "replicas": 3}'
```

Templates and data can also be URLs with `https://`. They are written to the
last part of the URL, and read again in every run, with retries if the server
does not answer:

```bash
dagger call -m templating render-from-file \
  --templates https://example.com/values.yaml.tmpl \
  --data-file https://example.com/prod.yaml \
  export --path /tmp/rendered
```

## Text

```bash
dagger call -m templating render-inline \
  --template-data 'hello {{ .name | upper }}' \
  --variables '{"name": "patrick"}'
```

## Missing variables

They are rendered as `<no value>`. With `--strict-mode` they are an error.

## Test

```bash
./tests/smoke/templating.sh
```
