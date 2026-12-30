package main

import "dagger/ansible/internal/dagger"

// galaxyScript runs ansible-galaxy with the arguments it was given, and again
// after a wait while it fails because of the connection or the server. All
// attempts happen in one exec, so none is answered from the cache.
//
// Running it again is safe: what is already installed is skipped.
const galaxyScript = `set -uo pipefail
log=$(mktemp)
for wait in ${GALAXY_RETRY_WAITS:-5 15 45} last; do
  ansible-galaxy "$@" 2>&1 | tee "${log}"
  code=${PIPESTATUS[0]}
  [ "${code}" -ne 0 ] || exit 0
  [ "${wait}" != last ] || exit "${code}"
  grep -qiE 'HTTP Code: (429|50[0234])|HTTP Error (429|50[0234])|returned error: (429|50[0234])|connection reset by peer|connection refused|timed out|temporary failure in name resolution|could not resolve host|remote end closed connection|unexpected eof' "${log}" || exit "${code}"
  echo "ansible-galaxy: not reachable, retrying in ${wait}s" >&2
  sleep "${wait}"
done`

// withGalaxy runs ansible-galaxy in ctr.
func withGalaxy(ctr *dagger.Container, args ...string) *dagger.Container {
	return ctr.WithExec(append([]string{"bash", "-c", galaxyScript, "ansible-galaxy"}, args...))
}
