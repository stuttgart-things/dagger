# argocd test fixtures

| Path | Used by |
|---|---|
| `verify-catalog-happy/`, `verify-catalog-dup/` | `argocd` `verify-catalog`, a valid catalog and one with a duplicate (`tests/smoke/argocd.sh`) |
| [clusterbook-cluster-philly.yaml](clusterbook-cluster-philly.yaml) | `kcl` `render-clusterbook-cluster` (`tests/smoke/kcl.sh`) |

The parameter files `appproject-*`, `application-*` and `applicationset-*` are
from functions that the `argocd` module no longer has. Nothing uses them.
