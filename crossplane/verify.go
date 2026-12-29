package main

import (
	"context"
	"dagger/crossplane/internal/dagger"
	"fmt"
	"strings"
)

// functionPort is the gRPC port a Composition Function listens on (crossplane's
// own Docker runtime maps the same port). Functions are served insecurely
// (plaintext h2c) via the --insecure flag, which the Development runtime dials.
const functionPort = 9443

// Verify performs offline, container-pinned verification of a Crossplane
// Configuration package. It runs four checks per example XR:
//
//  1. crossplane.yaml correctness (xpkg build, once per Configuration)
//  2. Layer 1 — each examples/xr*.yaml validated against the Configuration's own XRD
//  3. Layer 2 — each rendered kubernetes.m.crossplane.io Object validated
//     against the provider-kubernetes CRD schema
//  4. Layer 3 — each embedded `spec.forProvider.manifest` validated against
//     the built-in Kubernetes schemas (kubeconform default). Embedded
//     manifests whose kind is a CRD the harness has no schema for (e.g. a
//     Tekton PipelineRun) are skipped via -ignore-missing-schemas rather
//     than failing the layer — their correctness is owned by the renderer.
//  5. Layer 4 — the RENDERED composite's status validated against the status
//     subtree of the Configuration's own XRD. Layer 1 checks what goes in;
//     this checks what the Composition writes back out, which nothing else
//     did. A status field the Composition sets but the XRD does not declare
//     is not pruned — it fails the whole status apply, and with it every
//     compose, on the first live apply. See stuttgart-things/crossplane-configurations#283.
//
// Each Composition Function referenced by examples/functions.yaml is started as
// a Dagger service container and `crossplane render` is pointed at it via the
// "Development" runtime. crossplane render's default runtime instead starts each
// Function as a *nested* Docker container and dials its mapped gRPC port; inside
// this module's sandbox that nested Docker can't bring the container up (cgroup-v2
// subtree_control delegation fails on the runner), so render hangs for the full
// ~60s function-start grace and then fails with DeadlineExceeded / connection
// refused for any Docker-runtime Function (e.g. function-kcl). Running the
// Functions as Dagger services removes the nested Docker — and its per-XR 60s
// penalty — entirely. See stuttgart-things/dagger#300.
func (m *Crossplane) Verify(
	ctx context.Context,
	// a single Configuration directory (containing crossplane.yaml, apis/, examples/)
	src *dagger.Directory,
	// +optional
	// +default="v1.2.0"
	// provider-kubernetes version whose CRD schemas are used for Layer 2.
	// Should match the dependsOn entry in crossplane.yaml.
	providerKubernetesVersion string,
) (string, error) {

	base := m.XplaneContainer.
		WithEnvVariable("PROVIDER_K8S_VERSION", providerKubernetesVersion).
		WithDirectory("/src", src).
		WithWorkdir("/src")

	// Discover the Functions the Configuration's pipeline uses and run each as a
	// Dagger service. verify.sh rewrites functions.yaml so render dials these
	// services instead of starting Docker containers (see verifyScript).
	fns, err := discoverFunctions(ctx, base)
	if err != nil {
		return "", fmt.Errorf("verify: discovering functions: %w", err)
	}

	container := base.WithNewFile("/usr/local/bin/verify.sh", verifyScript)
	for _, fn := range fns {
		svc := dag.Container().
			From(fn.Package).
			WithExposedPort(functionPort).
			// crossplane's own Docker runtime runs the function image with
			// exactly this arg; --insecure serves plaintext gRPC, which the
			// Development runtime dials. UseEntrypoint:true appends --insecure to
			// the image's entrypoint (the function server binary) — without it
			// Dagger would try to exec "--insecure" as the command. Dagger waits
			// for the exposed port to accept connections before running
			// verify.sh, so the function is up before render — no readiness race.
			AsService(dagger.ContainerAsServiceOpts{
				Args:          []string{"--insecure"},
				UseEntrypoint: true,
			})
		// Bind under the Function's own name so the in-container render target
		// "dns:///<name>:9443" (set by verify.sh) resolves to this service.
		container = container.WithServiceBinding(fn.Name, svc)
	}

	// The report is on stdout. A failure has to show it as well.
	ctr := container.WithExec([]string{"sh", "/usr/local/bin/verify.sh"},
		dagger.ContainerWithExecOpts{Expect: dagger.ReturnTypeAny})
	code, err := ctr.ExitCode(ctx)
	if err != nil {
		return "", fmt.Errorf("verify: %w", err)
	}
	out, err := ctr.CombinedOutput(ctx)
	if err != nil {
		return "", fmt.Errorf("verify: %w", err)
	}
	if code != 0 {
		return "", fmt.Errorf("verify failed:\n%s", out)
	}
	return out, nil
}

// composFunction is a Composition Function discovered in examples/functions.yaml.
type composFunction struct {
	Name    string // metadata.name — also the service binding hostname
	Package string // spec.package — the runnable function runtime image
}

// discoverFunctions reads examples/functions.yaml and returns the Functions it
// declares. A missing or Function-less file yields no functions (not an error):
// render then runs unchanged and surfaces any resulting error itself.
func discoverFunctions(ctx context.Context, base *dagger.Container) ([]composFunction, error) {
	// Per-document eval (not `ea`): with evaluate-all, `.metadata.name` and
	// `.spec.package` each iterate over every Function node and `+` cross-products
	// them, scrambling name↔package pairs. Default eval runs the expression once
	// per document, keeping each pair intact. `// ""` guards a Function with no
	// spec.package against yq's null-string concat error; `|| true` so a missing
	// functions.yaml (yq exits non-zero) yields empty output, not a failed exec.
	raw, err := base.
		WithExec([]string{"sh", "-c",
			`yq 'select(.kind == "Function") | .metadata.name + " " + (.spec.package // "")' examples/functions.yaml 2>/dev/null || true`}).
		Stdout(ctx)
	if err != nil {
		return nil, err
	}

	var fns []composFunction
	for _, line := range strings.Split(raw, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue // skip blanks and Functions missing a package
		}
		fns = append(fns, composFunction{Name: fields[0], Package: fields[1]})
	}
	return fns, nil
}

// verifyScript implements the three-layer pipeline described above. It is
// intentionally a shell script so the entire flow runs in a single container
// exec — cheaper than chaining one Dagger exec per step.
const verifyScript = `#!/bin/sh
set -u

OK=1
CONFIG=$(yq -r '.metadata.name // ""' crossplane.yaml 2>/dev/null)
[ -z "${CONFIG}" ] && CONFIG=$(basename "$(pwd)")
echo "Configuration: ${CONFIG}"

# ---- crossplane.yaml + Composition structure check -----------------------
if BUILD_ERR=$(crossplane xpkg build 2>&1); then
  echo "  ✓ xpkg build"
else
  echo "  ✗ xpkg build"
  printf '%s\n' "${BUILD_ERR}" | sed 's/^/      /'
  OK=0
fi

# ---- Generate JSON schemas for XRD (Layer 1) -----------------------------
mkdir -p /schemas/xrds /schemas/provider
if [ -f apis/definition.yaml ]; then
  # openapi2jsonschema only processes kind=CustomResourceDefinition; rewrite
  # the XRD to that kind so the same converter handles both XRDs and CRDs.
  yq '.kind = "CustomResourceDefinition"' apis/definition.yaml > /tmp/xrd-as-crd.yaml
  if ! XRDGEN=$(cd /schemas/xrds && openapi2jsonschema /tmp/xrd-as-crd.yaml 2>&1); then
    echo "  ✗ XRD schema generation failed:"
    printf '%s\n' "${XRDGEN}" | sed 's/^/      /'
    OK=0
  fi
fi

# ---- Generate a status-only JSON schema (Layer 4) ------------------------
# Validating the whole rendered XR against the XRD does NOT work. Crossplane
# injects fields into both spec (resourceRefs, compositionRef, ...) and status
# (conditions, connectionDetails) when it generates the CRD, and none of them
# appear in the XRD an author writes — so every Configuration would fail on
# fields nobody wrote. Build instead a synthetic CRD whose single property IS
# the XRD's status subtree, plus the status fields Crossplane adds, and later
# validate only the rendered status against it.
mkdir -p /schemas/status
XR_KIND=$(yq -r '.spec.names.kind // ""' apis/definition.yaml 2>/dev/null)
if [ -f apis/definition.yaml ] && [ -n "${XR_KIND}" ]; then
  if ! STGEN=$(python3 -c '
import yaml, sys
d = yaml.safe_load(open("apis/definition.yaml")) or {}
versions = []
for v in (d.get("spec") or {}).get("versions") or []:
    schema = (((v.get("schema") or {}).get("openAPIV3Schema") or {}).get("properties") or {}).get("status")
    if not schema:
        continue
    # Crossplane adds these to every composite status. They are not in the
    # XRD, so without them a strict check flags them on every Configuration.
    props = schema.setdefault("properties", {})
    props.setdefault("conditions", {"type": "array", "items": {"type": "object", "x-kubernetes-preserve-unknown-fields": True}})
    props.setdefault("connectionDetails", {"type": "object", "properties": {"lastPublishedTime": {"type": "string"}}})
    props.setdefault("claimConditions", {"type": "object", "x-kubernetes-preserve-unknown-fields": True})
    versions.append({"name": v["name"], "served": True, "storage": not versions,
                     "schema": {"openAPIV3Schema": {"type": "object", "properties": {"status": schema}}}})
if not versions:
    sys.exit(0)
yaml.safe_dump({"apiVersion": "apiextensions.k8s.io/v1", "kind": "CustomResourceDefinition",
                "metadata": {"name": "renderedstatuses.verify.local"},
                "spec": {"group": "verify.local", "scope": "Namespaced",
                         "names": {"kind": "RenderedStatus", "plural": "renderedstatuses"},
                         "versions": versions}},
               open("/tmp/status-crd.yaml", "w"))
' 2>&1); then
    echo "  ✗ status schema generation failed:"
    printf "%s\n" "${STGEN}" | sed "s/^/      /"
    OK=0
  elif [ -s /tmp/status-crd.yaml ]; then
    if ! STJSON=$(cd /schemas/status && openapi2jsonschema /tmp/status-crd.yaml 2>&1); then
      echo "  ✗ status schema conversion failed:"
      printf "%s\n" "${STJSON}" | sed "s/^/      /"
      OK=0
    fi
  fi
fi

# ---- Generate JSON schemas for provider-kubernetes (Layer 2) -------------
# Cached per provider version via a marker file.
PROV_MARK="/schemas/provider/.ready-${PROVIDER_K8S_VERSION}"
if [ ! -f "${PROV_MARK}" ]; then
  rm -rf /schemas/provider && mkdir -p /schemas/provider
  # Three attempts: a dropped connection must not look like an invalid Object.
  for _i in 1 2 3; do
    PULL=$(crane export "xpkg.crossplane.io/crossplane-contrib/provider-kubernetes:${PROVIDER_K8S_VERSION}" /tmp/provider.tar 2>&1) && PULL="" && break
    sleep 2
  done
  if [ -n "${PULL}" ]; then
    echo "  ✗ provider-kubernetes ${PROVIDER_K8S_VERSION} could not be pulled:"
    printf '%s\n' "${PULL}" | sed 's/^/      /'
    exit 1
  fi
  mkdir -p /tmp/provider-extract
  tar -xf /tmp/provider.tar -C /tmp/provider-extract package.yaml
  # Include the full group in the filename so the legacy and modern Object
  # CRDs (kubernetes.crossplane.io vs kubernetes.m.crossplane.io) don't collide.
  if ! PROVGEN=$(cd /schemas/provider && FILENAME_FORMAT="{kind}_{fullgroup}_{version}" openapi2jsonschema /tmp/provider-extract/package.yaml 2>&1); then
    echo "  ✗ provider-kubernetes schema generation failed:"
    printf '%s\n' "${PROVGEN}" | sed 's/^/      /'
    OK=0
  fi
  : > "${PROV_MARK}"
fi


# ---- Collect extra resources for render (Layer 0.5) ----------------------
# Offline crossplane render has no cluster to read from, so anything a
# Composition looks up must be handed over as --extra-resources:
#   - an XR that sets spec.environmentConfig makes function-environment-configs
#     select an EnvironmentConfig by label ("expected exactly one required
#     resource, got 0" without it);
#   - a function requesting resources dynamically (function-kcl ExtraResources,
#     e.g. the cluster Configuration fetching AppSecretProfiles by name) gets an
#     empty answer and may fail the render on purpose.
# So every manifest in examples/ that is not an input XR (xr*.yaml) and not
# package metadata (Function, Configuration, Provider) is passed. Resources
# nobody requests are ignored by render. No-op when the Configuration ships none.
EXTRA_ARGS=""
EXTRA_FILES=""
for f in examples/*.yaml; do
  [ -f "${f}" ] || continue
  case "$(basename "${f}")" in xr*.yaml) continue ;; esac
  EXTRA_FILES="${EXTRA_FILES} ${f}"
done
: > /tmp/extra-resources.yaml
if [ -n "${EXTRA_FILES}" ]; then
  # One evaluate-all over every file, like before: yq separates the selected
  # documents itself, so no empty document reaches render.
  # shellcheck disable=SC2086
  yq ea 'select(.kind != null and .kind != "Function" and .kind != "Configuration" and .kind != "Provider" and .kind != "DeploymentRuntimeConfig")' ${EXTRA_FILES} > /tmp/extra-resources.yaml 2>/dev/null || true
fi
if [ -s /tmp/extra-resources.yaml ]; then
  EXTRA_ARGS="--extra-resources /tmp/extra-resources.yaml"
fi

# ---- Point Functions at their Dagger service containers (Layer 0.6) ------
# The module starts each Function as a Dagger service reachable at
# "<function-name>:9443" (see Verify in verify.go). crossplane render's default
# runtime would instead start each Function as a nested Docker container, which
# can't work inside this sandbox (#300). Rewrite functions.yaml so every Function
# uses the "Development" runtime targeting its service endpoint; render then
# dials the already-running service instead of launching a container.
# ---- Render ohne Core-Container (Layer 0.7) ------------------------------
# Ab CLI v2.3.0 ruft render "crossplane internal render" auf und startet dafuer
# per Default einen Docker-Container aus dem floating Tag
# xpkg.crossplane.io/crossplane/crossplane:stable. Beides ist hier falsch:
# verschachteltes Docker geht in diesem Sandbox nicht (#300, der Grund fuer die
# Development-Runtime unten), und ein floating Tag im Ausfuehrungspfad ist genau
# das, was Verify im Juni umgeworfen hat (#295).
#
# Gemessen (2026-08-21): die Development-Runtime allein hilft NICHT — auch mit
# allen Functions als Services startet die CLI den Core-Container.
#
# /usr/bin/crossplane-core ist der gepinnte Core (siehe container.go). Geprueft
# wird auf das FLAG, nicht auf die Version: eine aeltere CROSSPLANE_VERSION
# rendert in-process und kennt --crossplane-binary nicht.
CORE_ARGS=""
if crossplane render --help 2>&1 | grep -q -- '--crossplane-binary' && [ -x /usr/bin/crossplane-core ]; then
  CORE_ARGS="--crossplane-binary=/usr/bin/crossplane-core"
fi

FUNCTIONS_FILE=examples/functions.yaml
if [ -f examples/functions.yaml ]; then
  if yq ea 'with(select(.kind == "Function");
        .metadata.annotations["render.crossplane.io/runtime"] = "Development" |
        .metadata.annotations["render.crossplane.io/runtime-development-target"] = ("dns:///" + .metadata.name + ":9443"))' \
      examples/functions.yaml > /tmp/functions.dev.yaml 2>/dev/null \
      && [ -s /tmp/functions.dev.yaml ]; then
    FUNCTIONS_FILE=/tmp/functions.dev.yaml
  fi
fi

# ---- Per-XR loop ---------------------------------------------------------
FOUND_XR=0
for xr in examples/xr*.yaml; do
  [ -f "${xr}" ] || continue
  FOUND_XR=1
  name=$(basename "${xr}")
  status=""
  details=""

  # Layer 1: XR ↔ XRD
  if ERR=$(kubeconform -strict \
      -schema-location default \
      -schema-location '/schemas/xrds/{{.ResourceKind}}_{{.ResourceAPIVersion}}.json' \
      "${xr}" 2>&1); then
    status="XRD-valid"
  else
    status="XRD-INVALID"
    details="${details}\n${ERR}"
    OK=0
  fi

  # Render the Composition. ${FUNCTIONS_FILE} is the Development-runtime rewrite
  # of examples/functions.yaml (falls back to the original if the rewrite was a
  # no-op). ${EXTRA_ARGS} (unquoted, may be empty) supplies the extra resources.
  if RENDERED=$(crossplane render "${xr}" apis/composition.yaml "${FUNCTIONS_FILE}" ${EXTRA_ARGS} ${CORE_ARGS} 2>/tmp/render.err); then
    status="${status}, render-ok"

    # Layer 2: Object wrapper
    printf '%s\n' "${RENDERED}" | yq 'select(.kind == "Object")' > /tmp/objects.yaml
    if [ -s /tmp/objects.yaml ]; then
      if ERR=$(kubeconform -strict \
          -schema-location default \
          -schema-location '/schemas/provider/{{.ResourceKind}}_{{.Group}}_{{.ResourceAPIVersion}}.json' \
          /tmp/objects.yaml 2>&1); then
        status="${status}, object-valid"
      else
        status="${status}, object-INVALID"
        details="${details}\n${ERR}"
        OK=0
      fi
    fi

    # Layer 4: the rendered composite's status ↔ the XRD's status schema
    # Layer 1 checked what goes IN; this checks what the Composition writes
    # back OUT. Only the status subtree is validated, wrapped in a synthetic
    # kind — see the schema generation above for why the whole XR cannot be.
    # A status the Composition never sets yields an empty file and is skipped.
    if [ -n "${XR_KIND}" ] && [ -s /tmp/status-crd.yaml ]; then
      XR_VER=$(printf '%s\n' "${RENDERED}" | XR_KIND="${XR_KIND}" yq 'select(.kind == env(XR_KIND)) | .apiVersion' 2>/dev/null | head -1 | sed 's|.*/||')
      printf '%s\n' "${RENDERED}" | XR_KIND="${XR_KIND}" yq 'select(.kind == env(XR_KIND)) | .status' > /tmp/xr-status.yaml 2>/dev/null
      if [ -n "${XR_VER}" ] && [ -s /tmp/xr-status.yaml ] && [ "$(cat /tmp/xr-status.yaml)" != "null" ]; then
        {
          echo "apiVersion: verify.local/${XR_VER}"
          echo "kind: RenderedStatus"
          echo "metadata:"
          echo "  name: rendered-status"
          echo "status:"
          sed 's/^/  /' /tmp/xr-status.yaml
        } > /tmp/xr-status-doc.yaml
        if ERR=$(kubeconform -strict \
            -schema-location default \
            -schema-location '/schemas/status/{{.ResourceKind}}_{{.ResourceAPIVersion}}.json' \
            /tmp/xr-status-doc.yaml 2>&1); then
          status="${status}, status-valid"
        else
          status="${status}, status-INVALID"
          details="${details}\n${ERR}"
          OK=0
        fi
      fi
    fi

    # Layer 3: embedded manifests inside spec.forProvider.manifest
    # Embedded manifests may be arbitrary CRDs (e.g. Tekton PipelineRun) the
    # harness has no schema for. -ignore-missing-schemas skips those (so they
    # don't hard-fail the layer) while still strictly validating any embedded
    # core Kubernetes resources whose schema kubeconform can resolve.
    printf '%s\n' "${RENDERED}" | yq 'select(.kind == "Object") | .spec.forProvider.manifest' > /tmp/embedded.yaml
    if [ -s /tmp/embedded.yaml ]; then
      if ERR=$(kubeconform -strict -ignore-missing-schemas /tmp/embedded.yaml 2>&1); then
        status="${status}, embedded-valid"
      else
        status="${status}, embedded-INVALID"
        details="${details}\n${ERR}"
        OK=0
      fi
    fi
  else
    status="${status}, render-FAILED"
    details="${details}\n$(cat /tmp/render.err)"
    OK=0
  fi

  case "${status}" in
    *INVALID*|*FAILED*)
      printf "  ✗ %s: %s\n" "${name}" "${status}"
      printf "%b\n" "${details}" | sed 's/^/      /'
      ;;
    *)
      printf "  ✓ %s: %s\n" "${name}" "${status}"
      ;;
  esac
done

if [ "${FOUND_XR}" = "0" ]; then
  echo "  ✗ no examples/xr*.yaml found, so nothing could be verified"
  OK=0
fi

[ "${OK}" = "1" ] || exit 1
`
