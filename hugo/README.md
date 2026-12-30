# Hugo Dagger Module

> Needs Dagger CLI and engine **1.0 or later**. With 0.21, use a tag up to
> `v0.143.1`, see [Dagger version](../README.md#dagger-version).

Builds, serves and exports [Hugo](https://gohugo.io/) sites, by default
[reveal.js](https://revealjs.com/) presentations with the
[reveal-hugo](https://github.com/joshed-io/reveal-hugo) theme.

## Versions

| What | Version | Change it with |
|------|---------|----------------|
| Hugo | `0.173.1`, official image `ghcr.io/gohugoio/hugo` | `--hugo-version` (before the function name) |
| reveal-hugo | commit `94e8660849de` | `--theme github.com/joshed-io/reveal-hugo@<version>` |
| rclone (bucket sync) | `1.76.1` | |

Hugo removes deprecated functions in minor releases. The module replaces what
reveal-hugo still uses of them (`.Site.AllPages`, `.Site.Author`, `.Site.Data`)
in the vendored theme. The oldest Hugo version this works with is 0.156.0.

Your own `hugo.toml` is not changed. If the build fails with `project config key
languageCode was deprecated`, rename the key:

```toml
locale = "en-us"   # was: languageCode = "en-us"
```

## Functions

| Function | Returns |
|----------|---------|
| `init-site` | site directory with config, content and vendored theme |
| `build-and-export` | static content of a new site |
| `export-static-content` | static content of an existing site directory |
| `serve` | Hugo development server |
| `merge-markdowns` | one markdown file from several slides |
| `sync-minio-bucket` | content of a bucket |
| `build-sync-export` | static content, with a bucket copied to `images/` |

### Initialize a site

```bash
dagger call -m hugo init-site \
  --name test \
  --config tests/hugo/hugo.toml \
  --content tests/hugo/content \
  export --path /tmp/hugo/test
```

### Build and export

```bash
dagger call -m hugo build-and-export \
  --name blog \
  --config tests/hugo/hugo.toml \
  --content tests/hugo/content \
  export --path /tmp/blog/static

# With another Hugo version
dagger call -m hugo --hugo-version 0.172.4 build-and-export \
  --name blog \
  --config tests/hugo/hugo.toml \
  --content tests/hugo/content \
  export --path /tmp/blog/static

# From an existing site directory
dagger call -m hugo export-static-content \
  --site-dir /tmp/hugo/test \
  export --path /tmp/blog/static
```

### Development server

```bash
dagger call -m hugo serve \
  --config tests/hugo/hugo.toml \
  --content tests/hugo/content \
  --port 4144 \
  up --progress plain
```

### Merge Markdowns

```bash
dagger call -m hugo merge-markdowns \
  --src presentations/ \
  --presentation-file presentation.yaml \
  export --path /tmp/merged.md
```

This function reads a YAML presentation structure and merges multiple markdown files into a single output file. The YAML format should be:

```yaml
---
slides:
  agenda:
    order: 00
    file: 01_agenda.md
  intro:
    order: 01
    file: https://raw.githubusercontent.com/example/docs/main/intro.md
  content:
    order: 02
    file: 02_content.md
```

Features:
- Supports both local files and remote URLs (http/https)
- Local files are resolved relative to the `--src` directory
- Slides are automatically sorted by `order` field
- Output is a single merged markdown file with `---` separators between slides

### Buckets on MinIO or other S3 storage

```bash
# Only copy the bucket
dagger call -m hugo sync-minio-bucket \
  --endpoint https://artifacts.example.com \
  --bucket-name images \
  --access-key env://MINIO_USER \
  --secret-key env://MINIO_PASSWORD \
  export --path /tmp/images

# Build, copy the bucket to images/ and rewrite links to it
dagger call -m hugo build-sync-export \
  --name blog \
  --config tests/hugo/hugo.toml \
  --content tests/hugo/content \
  --endpoint https://artifacts.example.com \
  --bucket-name images \
  --access-key env://MINIO_USER \
  --secret-key env://MINIO_PASSWORD \
  export --path /tmp/site
```

`--insecure` skips TLS verification. `--alias-name` is accepted but has no
effect anymore. Both functions read the bucket again on every call.

## Serving Static Content

After building, you can serve the static content:

```bash
# Make content readable
chmod -R o+rX /tmp/blog/static

# Serve with nginx container
docker run --rm -p 8080:80 \
  -v "/tmp/blog/static:/usr/share/nginx/html" nginx
```

## Testing

```bash
task test-hugo   # runs tests/smoke/hugo.sh
```

## Resources

- [Hugo Documentation](https://gohugo.io/documentation/)
- [reveal-hugo](https://github.com/joshed-io/reveal-hugo)
- [rclone S3](https://rclone.org/s3/)
