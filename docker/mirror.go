package main

import (
	"context"
	"dagger/docker/internal/dagger"
	"errors"
	"fmt"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// renovate: datasource=docker depName=alpine
const alpineVersion = "3.25.1"

// fetchScript downloads the packages with all dependencies into
// /mirror/v<version>/<repository>/<arch>, the layout of an Alpine mirror.
//
// Every package has to be next to the index that lists it: a package of
// community usually depends on packages of main, and apk only finds those in
// main.
const fetchScript = `
. /etc/os-release
version="v$(echo "$VERSION_ID" | cut -d. -f1,2)"
arch=$(apk --print-arch)
base="https://dl-cdn.alpinelinux.org/alpine/$version"

repos=main
[ "$APK_REPO" = main ] || repos="main $APK_REPO"

: >/etc/apk/repositories
for repo in $repos; do echo "$base/$repo" >>/etc/apk/repositories; done
apk update

# apk fetch reports success for an unknown package, apk add does not.
apk add --simulate --quiet $APK_PACKAGES

mkdir -p /fetched
apk fetch --recursive --output /fetched $APK_PACKAGES

for repo in $repos; do
  dir="/mirror/$version/$repo/$arch"
  mkdir -p "$dir"
  wget -q -O "$dir/APKINDEX.tar.gz" "$base/$repo/$arch/APKINDEX.tar.gz"
  tar -xzOf "$dir/APKINDEX.tar.gz" APKINDEX |
    awk -F: '$1 == "P" { name = $2 } $1 == "V" { print name "-" $2 ".apk" }' |
    while read -r file; do
      [ ! -e "/fetched/$file" ] || mv "/fetched/$file" "$dir/"
    done
done

if [ -n "$(ls /fetched)" ]; then
  echo "not listed in any index:" $(ls /fetched) >&2
  exit 1
fi

{
  echo "APK mirror"
  echo
  echo "Generated:  $CACHE_BUSTER"
  echo "Image:      $IMAGE"
  echo "Alpine:     $version ($arch)"
  echo "Requested:  $APK_PACKAGES"
  echo
  echo "Packages:"
  (cd /mirror && find . -name '*.apk' | sort | sed 's|^\./|  |')
  echo
  echo "Usage, with the archive extracted to /mirror:"
  for repo in $repos; do
    [ "$repo" = main ] && op='>' || op='>>'
    echo "  echo /mirror/$version/$repo $op /etc/apk/repositories"
  done
  echo "  apk add $APK_PACKAGES"
} >/mirror/SUMMARY.txt
`

// MirrorApkPackages downloads Alpine packages with all dependencies and
// returns them as a zip archive that apk can install from without a network.
// +cache="session"
func (m *Docker) MirrorApkPackages(
	ctx context.Context,
	// Alpine-based image, its Alpine version decides about the packages
	// +optional
	// +default="python:3.13.7-alpine"
	image string,
	// Directory with a packages.yaml, used if packages-file is not set
	// +optional
	source *dagger.Directory,
	// Packages, separated by commas. Used if no file is given
	// +optional
	apkPackages string,
	// YAML file with a list "packages"
	// +optional
	packagesFile *dagger.File,
	// Alpine repository: main or community, which includes main
	// +optional
	// +default="main"
	apkRepo string,
	// Name of the archive without extension
	// +optional
	// +default="apk-packages"
	archiveName string,
) (*dagger.File, error) {
	if apkRepo != "main" && apkRepo != "community" {
		return nil, fmt.Errorf("invalid repository %q: must be main or community", apkRepo)
	}

	if packagesFile == nil && source != nil {
		packagesFile = source.File("packages.yaml")
	}

	packages := strings.FieldsFunc(apkPackages, func(r rune) bool { return r == ',' || r == ' ' })
	if packagesFile != nil {
		content, err := packagesFile.Contents(ctx)
		if err != nil {
			return nil, fmt.Errorf("read packages file: %w", err)
		}
		if packages, err = parsePackages(content); err != nil {
			return nil, err
		}
	}
	if len(packages) == 0 {
		return nil, errors.New("no packages: set apk-packages, packages-file or source")
	}

	// CACHE_BUSTER: the packages in the repository change, a cached download
	// would miss security fixes.
	mirror, err := dag.Container().
		From(image).
		WithUser("root").
		WithEnvVariable("IMAGE", image).
		WithEnvVariable("APK_REPO", apkRepo).
		WithEnvVariable("APK_PACKAGES", strings.Join(packages, " ")).
		WithEnvVariable("CACHE_BUSTER", time.Now().UTC().Format(time.RFC3339Nano)).
		WithExec([]string{"sh", "-euc", fetchScript}).
		Directory("/mirror").
		Sync(ctx)
	if err != nil {
		return nil, err
	}

	archive := "/" + archiveName + ".zip"
	return dag.Container().
		From("alpine:"+alpineVersion).
		WithExec([]string{"apk", "add", "--no-cache", "zip"}).
		WithDirectory("/mirror", mirror).
		WithWorkdir("/mirror").
		WithExec([]string{"zip", "-qr", archive, "."}).
		File(archive), nil
}

// parsePackages returns the list "packages" of a YAML file.
func parsePackages(content string) ([]string, error) {
	var file struct {
		Packages []string `yaml:"packages"`
	}
	if err := yaml.Unmarshal([]byte(content), &file); err != nil {
		return nil, fmt.Errorf("parse packages file: %w", err)
	}
	if len(file.Packages) == 0 {
		return nil, errors.New(`packages file has no list "packages"`)
	}
	return file.Packages, nil
}
