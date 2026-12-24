package sync

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AkashRajpurohit/git-sync/pkg/config"
	"github.com/AkashRajpurohit/git-sync/pkg/logger"
)

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir, "-c", "user.email=a@b", "-c", "user.name=t"}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestBranchCloneAndCheckout(t *testing.T) {
	logger.InitLogger("error")
	origin := t.TempDir()
	git(t, origin, "init", "-q", "-b", "main")
	git(t, origin, "commit", "-q", "--allow-empty", "-m", "init")
	git(t, origin, "branch", "dev")

	dest := filepath.Join(t.TempDir(), "r.git")
	cfg := config.Config{CloneType: "full", Branch: "dev"}
	if out, err := getGitCloneCommand(cfg.CloneType, cfg.Branch, dest, origin).CombinedOutput(); err != nil {
		t.Fatalf("clone: %v\n%s", err, out)
	}
	if got := git(t, dest, "branch", "--show-current"); got != "dev" {
		t.Fatalf("after clone on %q, want dev", got)
	}

	git(t, dest, "checkout", "-q", "main")
	if err := checkoutBranch(cfg, dest); err != nil {
		t.Fatal(err)
	}
	if got := git(t, dest, "branch", "--show-current"); got != "dev" {
		t.Fatalf("after checkout on %q, want dev", got)
	}
}
