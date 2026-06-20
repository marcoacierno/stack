package gitx

import (
	"os/exec"
	"testing"
)

// newTestRepo creates a temp git repo with one commit on branch "main" and
// returns a Git bound to it.
func newTestRepo(t *testing.T) *Git {
	t.Helper()
	dir := t.TempDir()
	runs := [][]string{
		{"init", "-q", "-b", "main"},
		{"config", "user.email", "test@example.com"},
		{"config", "user.name", "Test"},
		{"commit", "-q", "--allow-empty", "-m", "init"},
	}
	for _, args := range runs {
		c := exec.Command("git", args...)
		c.Dir = dir
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("setup git %v: %v\n%s", args, err, out)
		}
	}
	return &Git{Dir: dir}
}

func TestCurrentBranch(t *testing.T) {
	g := newTestRepo(t)
	br, err := g.CurrentBranch()
	if err != nil {
		t.Fatal(err)
	}
	if br != "main" {
		t.Fatalf("CurrentBranch = %q, want main", br)
	}
}

func TestCreateAndCheckoutAndExists(t *testing.T) {
	g := newTestRepo(t)

	if exists, err := g.BranchExists("feat"); err != nil || exists {
		t.Fatalf("BranchExists(feat) = %v,%v before create; want false,nil", exists, err)
	}
	if err := g.CreateAndCheckout("feat"); err != nil {
		t.Fatal(err)
	}
	if br, _ := g.CurrentBranch(); br != "feat" {
		t.Fatalf("after create, CurrentBranch = %q, want feat", br)
	}
	if exists, err := g.BranchExists("feat"); err != nil || !exists {
		t.Fatalf("BranchExists(feat) = %v,%v after create; want true,nil", exists, err)
	}
}

func TestConfigRoundTrip(t *testing.T) {
	g := newTestRepo(t)

	if v, err := g.ConfigGet("branch.feat.stackParent"); err != nil || v != "" {
		t.Fatalf("ConfigGet(missing) = %q,%v; want \"\",nil", v, err)
	}
	if err := g.ConfigSet("branch.feat.stackParent", "main"); err != nil {
		t.Fatal(err)
	}
	if v, err := g.ConfigGet("branch.feat.stackParent"); err != nil || v != "main" {
		t.Fatalf("ConfigGet = %q,%v; want main,nil", v, err)
	}
}

func TestDryRunSkipsMutation(t *testing.T) {
	g := newTestRepo(t)
	g.DryRun = true

	if err := g.CreateAndCheckout("feat"); err != nil {
		t.Fatal(err)
	}
	// With dry-run, the read methods do not honor DryRun, so query with a real Git.
	real := &Git{Dir: g.Dir}
	if exists, _ := real.BranchExists("feat"); exists {
		t.Fatal("dry-run CreateAndCheckout created the branch")
	}
}
