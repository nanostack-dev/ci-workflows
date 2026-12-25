package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// run builds nothing: it runs the package's main through `go run` so the test
// covers flag parsing and the exit code too.
func run(t *testing.T, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command("go", append([]string{"run", "."}, args...)...)
	out, err := cmd.Output()
	code := 0
	if e, ok := err.(*exec.ExitError); ok {
		code = e.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return string(out), code
}

func TestGoodWorkflowPasses(t *testing.T) {
	out, code := run(t, "-private", "testdata/good")
	if code != 0 || out != "" {
		t.Fatalf("want no findings, got exit %d:\n%s", code, out)
	}
}

func TestBadWorkflowFindsEveryRule(t *testing.T) {
	out, code := run(t, "-private", "testdata/bad")
	if code != 1 {
		t.Fatalf("want exit 1, got %d", code)
	}
	rules := map[string]bool{}
	for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
		parts := strings.SplitN(l, ": ", 3)
		if len(parts) >= 2 {
			rules[parts[1]] = true
		}
	}
	want := []string{"anonymous-github-download", "github-download-retry", "job-timeout", "permissions-top", "pin-actions", "required-check-paths", "runner-label", "setup-cache-self-hosted"}
	var got []string
	for r := range rules {
		got = append(got, r)
	}
	sort.Strings(got)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("rules:\n got  %v\n want %v\noutput:\n%s", got, want, out)
	}
}

func TestPublicRepoMayUseHostedRunners(t *testing.T) {
	out, _ := run(t, "testdata/bad")
	if strings.Contains(out, "ubuntu-latest: GitHub-hosted") {
		t.Fatalf("public repo flagged for a hosted runner:\n%s", out)
	}
}

// A step that sends a token but does not retry is still flagged, and the
// finding points at the URL's line inside the run block.
func TestTokenWithoutRetryIsFlagged(t *testing.T) {
	out, _ := run(t, "-private", "testdata/bad")
	if !strings.Contains(out, "bad.yml:33: github-download-retry") {
		t.Fatalf("want github-download-retry at bad.yml:33:\n%s", out)
	}
	if strings.Contains(out, "bad.yml:33: anonymous-github-download") {
		t.Fatalf("a step sending GH_TOKEN was flagged anonymous:\n%s", out)
	}
}

// The name of a workflow file does not make it a composite action.
func TestWorkflowNamedLikeAnActionIsChecked(t *testing.T) {
	dir := t.TempDir()
	workflows := filepath.Join(dir, ".github", "workflows")
	if err := os.MkdirAll(workflows, 0o755); err != nil {
		t.Fatal(err)
	}
	body := "on: push\njobs:\n  deploy:\n    runs-on: ubuntu-latest\n    steps: []\n"
	for _, name := range []string{"deploy-action.yml", "action.yml"} {
		if err := os.WriteFile(filepath.Join(workflows, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	out, _ := run(t, dir)
	for _, name := range []string{"deploy-action.yml", "action.yml"} {
		if !strings.Contains(out, "/"+name+":3: job-timeout") {
			t.Errorf("want job-timeout for %s:\n%s", name, out)
		}
	}
}
