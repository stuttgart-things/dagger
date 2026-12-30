package main

import (
	"dagger/hugo/internal/dagger"
	"strings"
	"time"
)

// rcloneVersion is the rclone/rclone tag used to read buckets.
//
// renovate: datasource=docker depName=rclone/rclone
const rcloneVersion = "1.76.1"

// ExportStaticContent builds an existing site and returns the static content.
// The theme is vendored if the site does not bring it.
func (m *Hugo) ExportStaticContent(
	// Site directory, e.g. from init-site
	siteDir *dagger.Directory,
	// The Theme to use, as a Hugo module path with an optional @version
	// +optional
	// +default="github.com/joshed-io/reveal-hugo"
	theme string,
) *dagger.Directory {
	themePath, _ := splitTheme(theme)

	ctr := m.container().
		WithDirectory("/src", siteDir).
		WithWorkdir("/src")

	return withVendoredTheme(ctr, theme).
		WithExec([]string{
			"hugo",
			"--minify",
			"--baseURL=/",
			"--cleanDestinationDir",
			"--theme", themePath,
		}).
		// Replace /%22/%22/ with /
		WithExec([]string{"sed", "-i", "s|/%22/%22/|/|g", "public/index.html"}).
		Directory("public")
}

// BuildAndExport creates a site, builds it and returns the static content
func (m *Hugo) BuildAndExport(
	// Name of the site and of its Hugo module
	name string,
	// Hugo configuration (hugo.toml)
	config *dagger.File,
	// Content directory
	content *dagger.Directory,
	// The Theme to use, as a Hugo module path with an optional @version
	// +optional
	// +default="github.com/joshed-io/reveal-hugo"
	theme string,
) *dagger.Directory {
	return m.ExportStaticContent(m.InitSite(name, config, content, theme), theme)
}

// BuildSyncExport builds a site, copies a bucket to images/ and points links
// to that bucket at the local copies
// +cache="session"
func (m *Hugo) BuildSyncExport(
	// Name of the site and of its Hugo module
	name string,
	// Hugo configuration (hugo.toml)
	config *dagger.File,
	// Content directory
	content *dagger.Directory,
	// The Theme to use, as a Hugo module path with an optional @version
	// +optional
	// +default="github.com/joshed-io/reveal-hugo"
	theme string,
	// S3 endpoint as used in the links, e.g. https://minio.example.com
	endpoint string,
	// S3 access key
	accessKey *dagger.Secret,
	// S3 secret key
	secretKey *dagger.Secret,
	// Bucket to copy
	bucketName string,
	// Not used anymore, kept for existing callers
	// +optional
	aliasName string,
	// Skip TLS verification of the endpoint
	// +optional
	insecure bool,
) *dagger.Directory {
	site := m.BuildAndExport(name, config, content, theme).
		WithDirectory("images", m.SyncMinioBucket(endpoint, accessKey, secretKey, bucketName, aliasName, insecure))

	bucketURL := strings.ReplaceAll(strings.TrimSuffix(endpoint, "/")+"/"+bucketName+"/", ".", `\.`)

	return m.container().
		WithDirectory("/src", site).
		WithWorkdir("/src").
		WithExec([]string{
			"find", ".", "-name", "*.html",
			"-exec", "sed", "-i", "s|" + bucketURL + "|images/|g", "{}", "+",
		}).
		Directory("/src")
}

// SyncMinioBucket returns the content of a bucket on MinIO or another S3
// compatible storage
// +cache="session"
func (m *Hugo) SyncMinioBucket(
	// S3 endpoint; https is assumed when it has no scheme
	endpoint string,
	// S3 access key
	accessKey *dagger.Secret,
	// S3 secret key
	secretKey *dagger.Secret,
	// Bucket to copy
	bucketName string,
	// Not used anymore, kept for existing callers
	// +optional
	aliasName string,
	// Skip TLS verification of the endpoint
	// +optional
	insecure bool,
) *dagger.Directory {
	if !strings.Contains(endpoint, "://") {
		endpoint = "https://" + endpoint
	}

	args := []string{"rclone", "copy", "src:" + bucketName, "/sync"}
	if insecure {
		args = append(args, "--no-check-certificate")
	}

	return dag.Container().
		From("rclone/rclone:"+rcloneVersion).
		WithEnvVariable("RCLONE_CONFIG_SRC_TYPE", "s3").
		WithEnvVariable("RCLONE_CONFIG_SRC_PROVIDER", "Minio").
		WithEnvVariable("RCLONE_CONFIG_SRC_ENDPOINT", endpoint).
		WithSecretVariable("RCLONE_CONFIG_SRC_ACCESS_KEY_ID", accessKey).
		WithSecretVariable("RCLONE_CONFIG_SRC_SECRET_ACCESS_KEY", secretKey).
		WithDirectory("/sync", dag.Directory()).
		// The bucket can change between runs, so never reuse a cached copy.
		WithEnvVariable("CACHE_BUSTER", time.Now().UTC().Format(time.RFC3339Nano)).
		WithExec(args).
		Directory("/sync")
}
