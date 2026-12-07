package daemon

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"kero/internal/proto"
)

// gitRepo makes a repository with a first commit on main.
func gitRepo(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	dir, _ := filepath.EvalSymlinks(t.TempDir())
	runGit(t, dir, "init", "-q")
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a\n"), 0o644)
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "first")
	return dir
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "init.defaultBranch=main", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// A session in a worktree of its own starts there, on its branch from
// the default branch, in the repository's project; closing it keeps the
// worktree unless asked, and removing one that would lose work needs
// Force.
func TestWorktreeSession(t *testing.T) {
	d := testDaemon(t)
	repo := gitRepo(t)
	d.projects = []proto.Project{{ID: "pr", Name: "repo", Dir: repo}}
	s, err := d.create(proto.CreateParams{Dir: repo, Worktree: "fix/login"})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(repo, ".kero", "worktrees", "fix-login")
	wt := s.Worktree
	if wt == nil || wt.Path != want || wt.Branch != "fix/login" || wt.Base != "main" || wt.Main != repo || s.Project != "pr" {
		t.Fatalf("session %+v, worktree %+v", s, wt)
	}
	if s.Panes[0].Dir != want {
		t.Errorf("the pane starts in %s", s.Panes[0].Dir)
	}
	if _, err := d.create(proto.CreateParams{Dir: repo, Worktree: "fix/login"}); err == nil {
		t.Error("made a second worktree where the first is")
	}
	if _, err := d.create(proto.CreateParams{Dir: repo, Worktree: "a b"}); err == nil {
		t.Error("made a branch of a bad name")
	}
	if _, err := d.create(proto.CreateParams{Dir: t.TempDir(), Worktree: "x"}); err == nil || !strings.Contains(err.Error(), "no git repository") {
		t.Errorf("outside a repository: %v", err)
	}

	os.WriteFile(filepath.Join(want, "b.txt"), []byte("b\n"), 0o644)
	wc, err := d.checkWorktree(s.ID)
	if err != nil || wc.Files != 1 || wc.Shared || !wc.Merged {
		t.Fatalf("check %+v, %v", wc, err)
	}
	if err := d.closeSession(proto.CloseParams{ID: s.ID, RemoveWorktree: true}); err == nil || !strings.Contains(err.Error(), "1 file changed") {
		t.Fatalf("removed a worktree with changes: %v", err)
	}
	if d.findPane(s.Panes[0].ID) == nil {
		t.Fatal("closed the session it refused")
	}
	if err := d.closeSession(proto.CloseParams{ID: s.ID, RemoveWorktree: true, Force: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(want); !os.IsNotExist(err) {
		t.Errorf("the worktree stays: %v", err)
	}

	// Closing alone keeps it; a session working in it shares it.
	s, err = d.create(proto.CreateParams{Dir: repo, Worktree: "docs", Base: "HEAD"})
	if err != nil {
		t.Fatal(err)
	}
	other, err := d.create(proto.CreateParams{Dir: s.Worktree.Path})
	if err != nil {
		t.Fatal(err)
	}
	if wc, _ := d.checkWorktree(s.ID); !wc.Shared {
		t.Error("not shared with a session in it")
	}
	if err := d.closeSession(proto.CloseParams{ID: s.ID, RemoveWorktree: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(s.Worktree.Path); err != nil {
		t.Errorf("removed a worktree another session works in: %v", err)
	}
	d.removeSession(other.ID)
}

func TestWorktreeStateFromMainHEAD(t *testing.T) {
	d := testDaemon(t)
	repo := gitRepo(t)
	d.projects = []proto.Project{{ID: "pr", Name: "repo", Dir: repo}}
	runGit(t, repo, "checkout", "--detach", "HEAD")
	s, err := d.create(proto.CreateParams{Dir: repo, Worktree: "wip", Base: "HEAD"})
	if err != nil {
		t.Fatal(err)
	}
	if s.Worktree == nil || s.Worktree.Base != "HEAD" {
		t.Fatalf("worktree = %+v", s.Worktree)
	}
	runGit(t, s.Worktree.Path, "commit", "-q", "--allow-empty", "-m", "work")
	wc, err := d.checkWorktree(s.ID)
	if err != nil {
		t.Fatal(err)
	}
	if wc.Unpushed != 1 || wc.Merged {
		t.Fatalf("check = %+v, want one unpushed commit and not merged", wc)
	}
	d.removeSession(s.ID)
}

// A session whose pane never starts leaves no worktree behind: the
// worktree it would have worked in goes with it, so that the next try at
// the same branch works.
func TestWorktreeGoneWhenPaneFails(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a shell that cannot run")
	}
	d := testDaemon(t)
	repo := gitRepo(t)
	d.projects = []proto.Project{{ID: "pr", Name: "repo", Dir: repo}}
	// A shell that cannot run: the pane fails to start.
	sh := filepath.Join(t.TempDir(), "shell")
	if err := os.WriteFile(sh, []byte("#!/bin/sh\nexit 0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(cfg, []byte("command = "+sh+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KERO_CONFIG", cfg)

	if _, err := d.create(proto.CreateParams{Dir: repo, Worktree: "fix/login"}); err == nil {
		t.Fatal("made a session whose pane cannot start")
	}
	path := filepath.Join(repo, ".kero", "worktrees", "fix-login")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("the worktree of the session that never started stays: %v", err)
	}
	// The branch is free again: the next try at it works.
	if err := os.Chmod(sh, 0o755); err != nil {
		t.Fatal(err)
	}
	s, err := d.create(proto.CreateParams{Dir: repo, Worktree: "fix/login"})
	if err != nil {
		t.Fatalf("the next try at the same branch: %v", err)
	}
	if s.Worktree == nil || s.Worktree.Path != path {
		t.Fatalf("session %+v, worktree %+v", s, s.Worktree)
	}
	d.removeSession(s.ID)
}

// The worktrees of a repository's own sessions are not its changes: the
// folder they went into is excluded, wherever the user put them.
func TestWorktreeExcludesItsOwnFolder(t *testing.T) {
	d := testDaemon(t)
	repo := gitRepo(t)
	d.projects = []proto.Project{{ID: "pr", Name: "repo", Dir: repo}}
	cfg := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(cfg, []byte("worktree-dir = wt\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KERO_CONFIG", cfg)

	s, err := d.create(proto.CreateParams{Dir: repo, Worktree: "fix"})
	if err != nil {
		t.Fatal(err)
	}
	if s.Worktree == nil || s.Worktree.Path != filepath.Join(repo, "wt", filepath.Base(repo), "fix") {
		t.Fatalf("session %+v, worktree %+v", s, s.Worktree)
	}
	if out := gitOut(t, repo, "status", "--porcelain"); strings.TrimSpace(out) != "" {
		t.Errorf("the worktree of the session is a change of the repository: %q", out)
	}
	d.removeSession(s.ID)
}

// gitOut runs git in dir and gives what it printed.
func gitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func TestWorktreePath(t *testing.T) {
	main := filepath.FromSlash("/src/kero")
	if got := worktreePath(main, "fix/login", ""); got != filepath.FromSlash("/src/kero/.kero/worktrees/fix-login") {
		t.Error(got)
	}
	if got := worktreePath(main, "x", filepath.FromSlash("/wt")); got != filepath.FromSlash("/wt/kero/x") {
		t.Error(got)
	}
	if got := worktreePath(main, "x", "../trees"); got != filepath.FromSlash("/src/trees/kero/x") {
		t.Error(got)
	}
}

// A directory whose git cannot be read is not "in no git repository": the
// failure is said as what it is, so a worktree is not refused under a name
// that says the files are not there.
func TestAddWorktreeSaysAGitThatCannotBeRead(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	d := testDaemon(t)
	// Outside any repository: the common case, and no failure.
	if _, err := d.addWorktree(t.TempDir(), "x", ""); err == nil || !strings.Contains(err.Error(), "is in no git repository") {
		t.Errorf("outside a repository: %v", err)
	}
	// A .git file that points nowhere names a gitdir git cannot read: the
	// directory is there, so this is a failure, not an absence.
	broken := t.TempDir()
	if err := os.WriteFile(filepath.Join(broken, ".git"), []byte("gitdir: /nonexistent/here\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := d.addWorktree(broken, "x", "")
	if err == nil || strings.Contains(err.Error(), "is in no git repository") {
		t.Fatalf("a git that cannot be read said %v, want its failure", err)
	}
	// The failure git gave is carried, whatever words its version gives
	// it: the command that failed names it.
	if !strings.Contains(err.Error(), "git rev-parse") {
		t.Errorf("said %v, want the git failure it read", err)
	}

	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("requires Unix directory permissions without root privileges")
	}
	// A repository that cannot be entered fails the chdir before git
	// runs: also a read that failed, not an absence.
	locked := t.TempDir()
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(locked, 0o700) })
	_, err = d.addWorktree(locked, "x", "")
	if err == nil || strings.Contains(err.Error(), "is in no git repository") {
		t.Errorf("a repository it could not enter said %v, want the chdir's failure", err)
	}
}
