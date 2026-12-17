package daemon

import (
	"bytes"
	"context"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"kero/internal/git"
	"kero/internal/proto"
)

// A pane in a repository has its branch and changes, which stay the same
// value until they change; an agent going to work starts a turn, whose
// changes the panel shows, and whose edits can be reverted once it stops.
func TestGitFollow(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	p := testPane(t)
	d := p.d
	d.log = log.New(io.Discard, "", 0)
	d.quit = make(chan struct{})
	d.panes = map[string]*pane{"p": p}
	d.git = newGitFollow(d)

	repo := realPath(t, t.TempDir())
	gitIn(t, repo, "init", "-q")
	os.WriteFile(filepath.Join(repo, "a.txt"), []byte("one\n"), 0o644)
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-q", "-m", "first")
	os.WriteFile(filepath.Join(repo, "a.txt"), []byte("one\ntwo\n"), 0o644)
	p.info.Dir = repo

	now := time.Now()
	d.git.look(now)
	g := p.info.Git
	if g == nil || g.Root != repo || g.Branch != "main" || g.Default != "main" || g.Files != 1 || g.Added != 1 {
		t.Fatalf("git info %+v", g)
	}
	d.git.look(now.Add(time.Second))
	if p.info.Git != g {
		t.Error("the info was replaced with nothing changed")
	}

	// The agent's turn: a snapshot of the worktree as it starts.
	p.mu.Lock()
	p.info.Agent = "claude"
	p.setStatus(proto.Working)
	p.mu.Unlock()
	for deadline := time.Now().Add(10 * time.Second); ; {
		p.mu.Lock()
		turn := p.info.Turn
		p.mu.Unlock()
		if turn != nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("no turn")
		}
		time.Sleep(20 * time.Millisecond)
	}
	os.WriteFile(filepath.Join(repo, "a.txt"), []byte("one\ntwo\nthree\n"), 0o644)
	ch, err := d.gitChanges(proto.GitParams{Pane: "p", Base: git.BaseTurn})
	if err != nil {
		t.Fatal(err)
	}
	if len(ch.Files) != 1 || ch.Files[0].Path != "a.txt" || ch.Files[0].Added != 1 {
		t.Fatalf("turn changes %+v", ch)
	}
	txt, err := d.gitText(proto.GitParams{Pane: "p", Base: git.BaseTurn, Path: "a.txt"})
	if err != nil || txt.Old != "one\ntwo\n" || txt.New != "one\ntwo\nthree\n" {
		t.Fatalf("text %+v, %v", txt, err)
	}
	if same, _ := d.gitText(proto.GitParams{Pane: "p", Base: git.BaseTurn, Path: "a.txt", Known: txt.Hash}); !same.Same || same.New != "" {
		t.Errorf("a known text sent again: %+v", same)
	}

	revert := proto.GitWriteParams{Pane: "p", Base: git.BaseTurn, Path: "a.txt", Hash: txt.Hash, Text: txt.Old}
	if _, err := d.gitRevert(revert); err == nil {
		t.Error("reverted under a working agent")
	}
	p.mu.Lock()
	p.setStatus(proto.Idle)
	p.mu.Unlock()
	if _, err := d.gitRevert(proto.GitWriteParams{Pane: "p", Base: git.BaseTurn, Path: "../x", Hash: txt.Hash, Text: "x"}); err == nil {
		t.Error("wrote outside the worktree")
	}
	if hash, err := d.gitRevert(revert); err != nil || hash != git.Hash([]byte(txt.Old)) {
		t.Fatal(hash, err)
	}
	if b, _ := os.ReadFile(filepath.Join(repo, "a.txt")); string(b) != "one\ntwo\n" {
		t.Errorf("reverted to %q", b)
	}
	if _, err := d.gitRevert(revert); err == nil {
		t.Error("reverted a file with no changes, or one changed since shown")
	}
}

// A revert, as a file written, has the pane's worktree show its changes
// anew at once — also for a pane in a directory of it, not the root
// itself, which is not a directory a refresh is asked of.
func TestRevertPokesThePane(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	p := testPane(t)
	d := p.d
	d.log = log.New(io.Discard, "", 0)
	d.quit = make(chan struct{})
	d.panes = map[string]*pane{"p": p}
	d.git = newGitFollow(d)

	repo := gitRepo(t)
	sub := filepath.Join(repo, "sub")
	os.Mkdir(sub, 0o755)
	os.WriteFile(filepath.Join(repo, "a.txt"), []byte("a\nb\n"), 0o644)
	p.info.Dir = sub

	now := time.Now()
	d.git.look(now)
	if g := p.info.Git; g == nil || g.Files != 1 || g.Added != 1 {
		t.Fatalf("the change shows: %+v", g)
	}
	txt, err := d.gitText(proto.GitParams{Pane: "p", Path: "a.txt"})
	if err != nil || txt.New != "a\nb\n" || txt.Old != "a\n" {
		t.Fatalf("text %+v, %v", txt, err)
	}
	if _, err := d.gitRevert(proto.GitWriteParams{Pane: "p", Path: "a.txt", Hash: txt.Hash, Text: txt.Old}); err != nil {
		t.Fatal(err)
	}
	d.git.look(now.Add(time.Second))
	if g := p.info.Git; g == nil || g.Files != 0 {
		t.Errorf("the pane is not told the revert: %+v", g)
	}
}

// A change of a file's mode is a change to revert: the revert puts the
// mode back with the text, and the file shows as it was.
func TestRevertPutsBackTheMode(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	p := testPane(t)
	d := p.d
	d.log = log.New(io.Discard, "", 0)
	d.panes = map[string]*pane{"p": p}
	repo := realPath(t, t.TempDir())
	gitIn(t, repo, "init", "-q")
	os.WriteFile(filepath.Join(repo, "a.txt"), []byte("one\n"), 0o644)
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-q", "-m", "first")
	p.info.Dir = repo
	full := filepath.Join(repo, "a.txt")
	// The file is made to run: the bytes are as they were.
	if err := os.Chmod(full, 0o755); err != nil {
		t.Fatal(err)
	}
	txt, err := d.gitText(proto.GitParams{Pane: "p", Base: git.BaseHead, Path: "a.txt"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.gitRevert(proto.GitWriteParams{Pane: "p", Base: git.BaseHead, Path: "a.txt", Hash: txt.Hash, Text: txt.Old}); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(full)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o644 {
		t.Errorf("the mode after the revert: %v", fi.Mode())
	}
	r, err := git.Open(context.Background(), repo)
	if err != nil {
		t.Fatal(err)
	}
	changed, err := r.Changed(context.Background(), "HEAD", "a.txt")
	if err != nil || changed {
		t.Errorf("the file after the revert: changed=%v, %v", changed, err)
	}
}

// A status that cannot be read is said, as the worktree's own finding is:
// the numbers the pane shows stay as they were, and nothing would say why
// they never move again. A directory that holds no worktree is not a
// failure to say.
func TestGitStatusThatFailedIsSaid(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	var logs bytes.Buffer
	p := testPane(t)
	d := p.d
	d.log = log.New(&logs, "", 0)
	g := newGitFollow(d)

	// A folder with no worktree of its own: the common case.
	plain := realPath(t, t.TempDir())
	rs := &repoStatus{repo: git.Repo{Root: plain}}
	g.refresh(rs, rs.repo.Stamp(""), time.Now())
	if !rs.failed {
		t.Fatal("a folder with no worktree was read as a status")
	}
	if logs.Len() != 0 {
		t.Errorf("a folder with no worktree was said: %q", logs.String())
	}

	// One that is there but cannot be read is said, with its root.
	notADir := filepath.Join(plain, "not-a-folder")
	if err := os.WriteFile(notADir, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	rs = &repoStatus{repo: git.Repo{Root: notADir}}
	g.refresh(rs, rs.repo.Stamp(""), time.Now())
	if !rs.failed {
		t.Fatal("a worktree that could not be read was read as a status")
	}
	if !strings.Contains(logs.String(), notADir) {
		t.Errorf("a status that failed was not said: %q", logs.String())
	}
}

// Reverting a hunk of a renamed file writes to its current name.
func TestRevertHunkOfRenamedFile(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	p := testPane(t)
	d := p.d
	d.log = log.New(io.Discard, "", 0)
	d.panes = map[string]*pane{"p": p}
	repo := realPath(t, t.TempDir())
	gitIn(t, repo, "init", "-q")
	os.WriteFile(filepath.Join(repo, "a.txt"), []byte("one\n"), 0o644)
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-q", "-m", "first")
	p.info.Dir = repo
	// The agent renamed the file.
	if err := os.Rename(filepath.Join(repo, "a.txt"), filepath.Join(repo, "b.txt")); err != nil {
		t.Fatal(err)
	}
	txt, err := d.gitText(proto.GitParams{Pane: "p", Base: git.BaseHead, Path: "b.txt", OldPath: "a.txt"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.gitRevert(proto.GitWriteParams{Pane: "p", Base: git.BaseHead, Path: "b.txt", OldPath: "a.txt", Hash: txt.Hash, Text: txt.Old}); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(repo, "b.txt")); err != nil || string(b) != "one\n" {
		t.Errorf("current file: %q, %v", b, err)
	}
	if _, err := os.Stat(filepath.Join(repo, "a.txt")); !os.IsNotExist(err) {
		t.Errorf("old name unexpectedly restored: %v", err)
	}
}

func TestGitReposAndSubrepoOperations(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	p := testPane(t)
	d := p.d
	d.log = log.New(io.Discard, "", 0)
	d.quit = make(chan struct{})
	d.panes = map[string]*pane{"p": p}
	d.git = newGitFollow(d)

	parent := gitRepo(t)
	sub := filepath.Join(parent, "apps", "web")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	gitIn(t, sub, "init", "-q")
	os.WriteFile(filepath.Join(sub, "s.txt"), []byte("one\n"), 0o644)
	gitIn(t, sub, "add", "-A")
	gitIn(t, sub, "commit", "-q", "-m", "init")
	os.WriteFile(filepath.Join(sub, "s.txt"), []byte("one\ntwo\n"), 0o644)

	// A bogus empty .git directory must not be reported as a repository.
	if err := os.MkdirAll(filepath.Join(parent, "fake", ".git"), 0o755); err != nil {
		t.Fatal(err)
	}

	p.info.Dir = parent
	p.info.Turn = &proto.Turn{Root: parent, Tree: "HEAD", At: time.Now().UnixMilli()}

	res, err := d.gitRepos(proto.GitReposParams{Dir: parent})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Repos) != 1 || res.Repos[0].Rel != "apps/web" || res.Repos[0].Root != sub || res.Repos[0].Branch != "main" || res.Repos[0].Default != "main" {
		t.Fatalf("gitRepos = %+v, want single apps/web repo at %s", res.Repos, sub)
	}

	// Plain directory (not a git repo) still discovers nested repos.
	plain := realPath(t, t.TempDir())
	plainSub := filepath.Join(plain, "api")
	if err := os.Mkdir(plainSub, 0o755); err != nil {
		t.Fatal(err)
	}
	gitIn(t, plainSub, "init", "-q")
	gitIn(t, plainSub, "commit", "-q", "--allow-empty", "-m", "init")
	plainRes, err := d.gitRepos(proto.GitReposParams{Dir: plain})
	if err != nil || len(plainRes.Repos) != 1 || plainRes.Repos[0].Rel != "api" {
		t.Fatalf("plain gitRepos = %+v, %v", plainRes.Repos, err)
	}

	// Filesystem root and home directory are never scanned.
	home := realPath(t, t.TempDir())
	homeSub := filepath.Join(home, "proj")
	os.Mkdir(homeSub, 0o755)
	gitIn(t, homeSub, "init", "-q")
	t.Setenv("HOME", home)
	if hr, err := d.gitRepos(proto.GitReposParams{Dir: home}); err != nil || len(hr.Repos) != 0 {
		t.Fatalf("home gitRepos = %+v, %v; want empty", hr.Repos, err)
	}
	if rr, err := d.gitRepos(proto.GitReposParams{Dir: string(filepath.Separator)}); err != nil || len(rr.Repos) != 0 {
		t.Fatalf("root gitRepos = %+v, %v; want empty", rr.Repos, err)
	}

	// Parent sees apps/web as an added subrepo; selecting Dir=sub shows s.txt.
	pch, err := d.gitChanges(proto.GitParams{Pane: "p", Base: git.BaseHead})
	if err != nil {
		t.Fatal(err)
	}
	if len(pch.Files) != 1 || pch.Files[0].Path != "apps/web" || !pch.Files[0].Subrepo || pch.Files[0].Status != "added" {
		t.Fatalf("parent changes = %+v", pch.Files)
	}
	sch, err := d.gitChanges(proto.GitParams{Pane: "p", Base: git.BaseHead, Dir: sub})
	if err != nil {
		t.Fatal(err)
	}
	if sch.Root != sub || len(sch.Files) != 1 || sch.Files[0].Path != "s.txt" || sch.Default != "main" {
		t.Fatalf("sub changes = %+v", sch)
	}
	txt, err := d.gitText(proto.GitParams{Pane: "p", Base: git.BaseHead, Dir: sub, Path: "s.txt"})
	if err != nil || txt.Old != "one\n" || txt.New != "one\ntwo\n" {
		t.Fatalf("sub text = %+v, %v", txt, err)
	}
	// A turn belonging to parent cannot be queried against sub.
	if _, err := d.gitChanges(proto.GitParams{Pane: "p", Base: git.BaseTurn, Dir: sub}); err == nil {
		t.Error("queried parent's turn against nested repo without error")
	}

	// gitStatus caches and refreshes immediately after pokeAt.
	st, err := d.gitStatus(proto.GitParams{Dir: sub})
	if err != nil || st.Files != 1 || st.Added != 1 {
		t.Fatalf("sub status = %+v, %v", st, err)
	}
	os.WriteFile(filepath.Join(sub, "s.txt"), []byte("one\ntwo\nthree\n"), 0o644)
	d.pokeAt(filepath.Join(sub, "s.txt"))
	st, err = d.gitStatus(proto.GitParams{Dir: sub})
	if err != nil || st.Added != 2 {
		t.Fatalf("sub status after poke = %+v, %v; want +2", st, err)
	}
}

// A nested worktree can disappear while its diff is open. Both the tree
// and the file hash can be valid in the parent, so neither pins the root.
func TestGitRejectsGoneNestedWorktree(t *testing.T) {
	parent := gitRepo(t)
	sub := filepath.Join(parent, "sub")
	// A linked worktree shares its objects with the parent. Moving its
	// .git file leaves the cached GitDir and its stamp intact.
	runGit(t, parent, "worktree", "add", "-q", "--detach", sub, "HEAD")
	r, err := git.Open(t.Context(), sub)
	if err != nil {
		t.Fatal(err)
	}
	tree, err := r.Snapshot(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	p := testPane(t)
	d := p.d
	d.panes = map[string]*pane{"p": p}
	d.git = newGitFollow(d)
	p.info.Dir = parent
	p.info.Turn = &proto.Turn{Root: sub, Tree: tree}
	for _, root := range []string{parent, sub} {
		if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("changed\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	args := proto.GitParams{Pane: "p", Dir: sub, Base: git.BaseTurn, Path: "a.txt"}
	shown, err := d.gitText(args)
	if err != nil || shown.Old != "a\n" || shown.New != "changed\n" {
		t.Fatalf("nested text = %+v, %v", shown, err)
	}
	if st, err := d.gitStatus(args); err != nil || st.Root != sub {
		t.Fatalf("nested status = %+v, %v", st, err)
	}
	if err := os.Rename(filepath.Join(sub, ".git"), filepath.Join(t.TempDir(), "gitfile")); err != nil {
		t.Fatal(err)
	}
	if _, err := d.gitStatus(args); err == nil {
		t.Error("returned cached status after the worktree disappeared")
	}
	if _, err := d.gitChanges(proto.GitParams{Pane: "p", Dir: sub, Base: git.BaseHead}); err == nil {
		t.Error("listed the enclosing worktree")
	}
	if _, err := d.gitText(args); err == nil {
		t.Error("read the parent's file")
	}
	if _, err := d.gitPatch(args); err == nil {
		t.Error("read the parent's patch")
	}
	write := proto.GitWriteParams{Pane: "p", Dir: sub, Base: git.BaseTurn, Path: args.Path, Hash: shown.Hash, Text: shown.Old}
	if _, err := d.gitRevert(write); err == nil {
		t.Error("reverted a file after its worktree disappeared")
	}
	for _, root := range []string{parent, sub} {
		if b, err := os.ReadFile(filepath.Join(root, "a.txt")); err != nil || string(b) != shown.New {
			t.Errorf("file in %q after failed revert = %q, %v", root, b, err)
		}
	}
}

func TestNestedGitKeepsTrailingSpace(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows paths do not end in a space")
	}
	parent := gitRepo(t)
	other := filepath.Join(parent, "lib")
	sub := other + " "
	for _, dir := range []string{other, sub} {
		runGit(t, parent, "init", "-q", dir)
		runGit(t, dir, "commit", "-q", "--allow-empty", "-m", "first")
		if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte(dir), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	d := new(Daemon)
	args := proto.GitParams{Dir: sub, Base: git.BaseHead, Path: "a.txt"}
	if st, err := d.gitStatus(args); err != nil || st.Root != sub {
		t.Errorf("status = %+v, %v", st, err)
	}
	if changes, err := d.gitChanges(args); err != nil || changes.Root != sub {
		t.Errorf("changes = %+v, %v", changes, err)
	}
	if txt, err := d.gitText(args); err != nil || txt.New != sub {
		t.Errorf("text = %+v, %v", txt, err)
	}
	runGit(t, sub, "init", "-q", "inner")
	if repos, err := d.gitRepos(proto.GitReposParams{Dir: sub}); err != nil || len(repos.Repos) != 1 || repos.Repos[0].Root != filepath.Join(sub, "inner") {
		t.Errorf("nested repos = %+v, %v", repos, err)
	}
}
