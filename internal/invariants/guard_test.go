package invariants

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	usesLine = regexp.MustCompile(`(?m)^\s*(?:-\s*)?uses:\s*(\S+)`)
	pinned   = regexp.MustCompile(`@[0-9a-f]{40}$`)
	buildKey = regexp.MustCompile(`(?m)^\s*build:`)
)

// unpinned lists actions not pinned by full commit SHA. The house reviewer is the one exception.
func unpinned(workflow string) []string {
	var out []string
	for _, m := range usesLine.FindAllStringSubmatch(workflow, -1) {
		if !pinned.MatchString(m[1]) && !strings.HasSuffix(m[1], "pi-review-reusable.yml@main") {
			out = append(out, m[1])
		}
	}
	return out
}

// composeProblems says why a compose file breaks the rules: the box never compiles, and the service
// keeps its memory cap (house sheet 2.17, trap 18).
func composeProblems(compose string) []string {
	var out []string
	if buildKey.MatchString(compose) {
		out = append(out, "must not build")
	}
	if !strings.Contains(compose, "mem_limit:") || !strings.Contains(compose, "memswap_limit:") {
		out = append(out, "needs a memory cap")
	}
	return out
}

func TestGuardRulesReject(t *testing.T) {
	sha := strings.Repeat("a", 40)
	if got := unpinned("  - uses: actions/checkout@v7\r\n  - uses: a/b@" + sha + " # v1\r\n"); len(got) != 1 {
		t.Fatalf("got %v", got)
	}
	if got := composeProblems("services:\n  x:\n    build: .\n"); len(got) != 2 {
		t.Fatalf("got %v", got)
	}
}

func TestActionsArePinned(t *testing.T) {
	files, err := filepath.Glob("../../.github/workflows/*.yml")
	if err != nil || len(files) == 0 {
		t.Fatalf("no workflows found: %v", err)
	}
	for _, f := range files {
		body, err := os.ReadFile(f) //nolint:gosec // the repo's own workflows
		if err != nil {
			t.Fatal(err)
		}
		if got := unpinned(string(body)); len(got) > 0 {
			t.Errorf("%s: unpinned %v", f, got)
		}
	}
}

func TestComposeRules(t *testing.T) {
	body, err := os.ReadFile("../../docker-compose.yml")
	if err != nil {
		t.Fatal(err)
	}
	if got := composeProblems(string(body)); len(got) > 0 {
		t.Errorf("docker-compose.yml %v", got)
	}
}

// Only the placeholder may be committed under the embed directory.
func TestNoBuiltFilesCommitted(t *testing.T) {
	cmd := exec.CommandContext(t.Context(), "git", "ls-files", "--", "internal/webui/dist")
	cmd.Dir = "../.."
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(out)); got != "internal/webui/dist/.gitkeep" {
		t.Errorf("tracked under internal/webui/dist: %q", got)
	}
}
