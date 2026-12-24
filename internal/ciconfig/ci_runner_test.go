package ciconfig_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The repository is public and a pull request can change its workflows, so no
// job may reach a self-hosted runner. Runner routing only takes effect inside
// GitHub Actions, so the rule is pinned here.
func TestWorkflowsUseOnlyGitHubHostedRunners(t *testing.T) {
	files, err := filepath.Glob("../../.github/workflows/*.yml")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no workflow files found")
	}
	allowed := map[string]bool{
		"ubuntu-latest":    true,
		"macos-latest":     true,
		"${{ matrix.os }}": true,
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.Contains(trimmed, "self-hosted") || strings.Contains(trimmed, "runner.environment") {
				t.Errorf("%s:%d refers to a self-hosted runner: %s", filepath.Base(file), i+1, trimmed)
			}
			runsOn, ok := strings.CutPrefix(trimmed, "runs-on:")
			if !ok {
				continue
			}
			if value := strings.TrimSpace(runsOn); !allowed[value] {
				t.Errorf("%s:%d runs-on = %q, want a GitHub-hosted runner", filepath.Base(file), i+1, value)
			}
		}
	}
}

// `${{ matrix.os }}` is only safe while every matrix value is a GitHub-hosted runner.
func TestCIMatrixListsOnlyGitHubHostedRunners(t *testing.T) {
	data, err := os.ReadFile("../../.github/workflows/ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	if want := "os: [ubuntu-latest, macos-latest]"; !strings.Contains(string(data), want) {
		t.Errorf("ci.yml no longer has the matrix %q", want)
	}
}
