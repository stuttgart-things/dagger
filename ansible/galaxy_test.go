package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// runGalaxy runs galaxyScript with a fake ansible-galaxy that prints message
// and fails until it was called succeedAt times. It returns the number of calls.
func runGalaxy(t *testing.T, message, succeedAt string) (int, error) {
	t.Helper()

	dir := t.TempDir()
	calls := filepath.Join(dir, "calls")
	fake := "#!/bin/sh\necho \"$*\" >>" + calls + "\n[ $(wc -l <" + calls + ") -lt " + succeedAt + " ] || exit 0\necho '" + message + "' >&2\nexit 7\n"
	if err := os.WriteFile(filepath.Join(dir, "ansible-galaxy"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("bash", "-c", galaxyScript, "ansible-galaxy", "install", "-r", "with space.yml")
	cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"), "GALAXY_RETRY_WAITS=0 0 0")
	runErr := cmd.Run()

	content, err := os.ReadFile(calls)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(content)), "\n")
	if lines[0] != "install -r with space.yml" {
		t.Errorf("arguments = %q", lines[0])
	}
	return len(lines), runErr
}

func TestGalaxyScript(t *testing.T) {
	const unavailable = "[ERROR]: Error when finding available api versions from default (https://galaxy.ansible.com) (HTTP Code: 503, Message: Service Unavailable)"

	for _, tc := range []struct {
		name, message, succeedAt string
		calls                    int
		fails                    bool
	}{
		{"first attempt", "", "1", 1, false},
		{"galaxy unavailable", unavailable, "3", 3, false},
		{"git server error", "fatal: unable to access: The requested URL returned error: 502", "2", 2, false},
		{"stays unavailable", unavailable, "99", 4, true},
		{"unknown collection", "[ERROR]: Failed to resolve the requested dependencies map", "99", 1, true},
		{"not found", "(HTTP Code: 404, Message: Not Found)", "99", 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls, err := runGalaxy(t, tc.message, tc.succeedAt)
			if calls != tc.calls {
				t.Errorf("%d calls, want %d", calls, tc.calls)
			}
			if (err != nil) != tc.fails {
				t.Errorf("err = %v, want failure: %t", err, tc.fails)
			}
			if exit, ok := err.(*exec.ExitError); ok && exit.ExitCode() != 7 {
				t.Errorf("exit code = %d, want that of ansible-galaxy", exit.ExitCode())
			}
		})
	}
}
