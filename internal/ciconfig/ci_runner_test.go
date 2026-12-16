package ciconfig_test

import (
	"os"
	"strings"
	"testing"
)

// Runner routing only takes effect inside GitHub Actions, so the expressions are pinned here.
func TestCIRunnerRouting(t *testing.T) {
	data, err := os.ReadFile("../../.github/workflows/ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	for name, line := range map[string]string{
		"keeps forks and Dependabot off the self-hosted Mac": `runs-on: ${{ matrix.os == 'macos-latest' && (github.event_name != 'pull_request' || (github.event.pull_request.head.repo.full_name == github.repository && github.event.pull_request.user.login != 'dependabot[bot]')) && fromJSON('["self-hosted","macOS","ARM64"]') || matrix.os }}`,
		"leaves the Go cache of the self-hosted Mac alone":   `cache: ${{ runner.environment == 'github-hosted' || runner.os != 'macOS' }}`,
	} {
		if !strings.Contains(string(data), line) {
			t.Errorf("the workflow no longer %s", name)
		}
	}
}
