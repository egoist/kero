package daemon

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"kero/internal/git"
	"kero/internal/proto"
	"kero/internal/settings"
)

// gitFollow follows the git worktrees the panes work in: each one's
// branch and changes (proto.Pane.Git), and the snapshots of agents' turns
// (proto.Pane.Turn). It looks once a second, at the files of each
// worktree's git directory alone, and runs git status only when one of
// them changed, when a pane's status did, while an agent works there
// (every few seconds), and now and then besides; never on a fast poll.
type gitFollow struct {
	d    *Daemon
	wake chan struct{}

	mu    sync.Mutex
	poked map[string]bool        // directories whose worktree to refresh now
	dirs  map[string]dirRepo     // the worktree of each directory, as last found
	repos map[string]*repoStatus // by root

	// subMu guards subs, the status cache for nested repositories queried
	// on demand via git.status (separate from loop's repos to avoid racing).
	subMu sync.Mutex
	subs  map[string]subRepoStatus
}

// subRepoStatus is a snapshot of a nested repository's cached status, stored
// by value so callers can inspect it after releasing subMu.
type subRepoStatus struct {
	repo  git.Repo
	info  *proto.GitInfo
	stamp string
	at    time.Time
	slow  int
}

// dirRepo is the worktree holding a directory, and when that was found.
type dirRepo struct {
	repo git.Repo // Root "" for none
	at   time.Time
}

// repoStatus is a worktree's status as last found.
type repoStatus struct {
	repo  git.Repo
	info  *proto.GitInfo // replaced whole on a change, never changed
	stamp string
	at    time.Time
	// failed is true of a status ask that did not answer: it backs off
	// the next ask to gitWorkingStep, as a stamp that does not move would
	// otherwise ask again every second.
	failed bool
	// slow counts the refreshes in a row that ran out of time, past two
	// of which only a poke refreshes it: a huge repository, or one on a
	// network's disk.
	slow int
}

const (
	gitTimeout     = 3 * time.Second  // a refresh's git status
	gitWorkingStep = 4 * time.Second  // between refreshes while an agent works there
	gitIdleStep    = 30 * time.Second // between refreshes otherwise
)

func newGitFollow(d *Daemon) *gitFollow {
	return &gitFollow{
		d:     d,
		wake:  make(chan struct{}, 1),
		poked: map[string]bool{},
		dirs:  map[string]dirRepo{},
		repos: map[string]*repoStatus{},
		subs:  map[string]subRepoStatus{},
	}
}

// pokeSub invalidates cached git.status entries overlapping root so edits
// written through kerod refresh the selected sub-repository immediately.
func (g *gitFollow) pokeSub(root string) {
	if g == nil || root == "" {
		return
	}
	g.subMu.Lock()
	for k, rs := range g.subs {
		if proto.Within(k, root) || proto.Within(root, k) ||
			rs.repo.Root != "" && (proto.Within(rs.repo.Root, root) || proto.Within(root, rs.repo.Root)) {
			rs.at = time.Time{}
			rs.slow = 0
			g.subs[k] = rs
		}
	}
	g.subMu.Unlock()
}

// poke asks for the worktree of dir to be refreshed at once, as when a
// pane's status changed.
func (g *gitFollow) poke(dir string) {
	if g == nil || dir == "" {
		return
	}
	g.mu.Lock()
	g.poked[dir] = true
	g.mu.Unlock()
	select {
	case g.wake <- struct{}{}:
	default:
	}
}

func (g *gitFollow) loop() {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-t.C:
		case <-g.wake:
		case <-g.d.quit:
			return
		}
		g.look(time.Now())
	}
}

// look refreshes the worktrees that may have changed, and gives the panes
// theirs.
func (g *gitFollow) look(now time.Time) {
	on := settings.Load().GitStatus
	type paneDir struct {
		p       *pane
		dir     string
		working bool
	}
	g.d.mu.Lock()
	panes := make([]paneDir, 0, len(g.d.panes))
	for _, p := range g.d.panes {
		panes = append(panes, paneDir{p: p})
	}
	g.d.mu.Unlock()
	for i := range panes {
		p := panes[i].p
		p.mu.Lock()
		if !p.closed && p.info.Status != proto.Exited {
			panes[i].dir = p.info.WorkDir()
			panes[i].working = p.info.Status == proto.Working
		}
		p.mu.Unlock()
	}

	g.mu.Lock()
	poked := g.poked
	g.poked = map[string]bool{}
	g.mu.Unlock()

	// Each pane's worktree, and what each worktree has of the panes.
	roots := map[*pane]string{}
	type use struct{ working, poked bool }
	uses := map[string]*use{}
	if on {
		for _, pd := range panes {
			if pd.dir == "" {
				continue
			}
			r := g.repoOf(pd.dir, now, poked[pd.dir])
			if r.Root == "" {
				continue
			}
			roots[pd.p] = r.Root
			u := uses[r.Root]
			if u == nil {
				u = &use{}
				uses[r.Root] = u
				g.mu.Lock()
				if g.repos[r.Root] == nil {
					g.repos[r.Root] = &repoStatus{repo: r}
				}
				g.mu.Unlock()
			}
			u.working = u.working || pd.working
			u.poked = u.poked || poked[pd.dir]
		}
	}

	g.mu.Lock()
	for root := range g.repos {
		if uses[root] == nil {
			delete(g.repos, root)
		}
	}
	work := make(map[string]*repoStatus, len(g.repos))
	for root, rs := range g.repos {
		work[root] = rs
	}
	g.mu.Unlock()

	for root, rs := range work {
		u := uses[root]
		branch := ""
		if rs.info != nil {
			branch = rs.info.Branch
		}
		stamp := rs.repo.Stamp(branch)
		// A stamp that does not move is asked of again only after a step:
		// a failed ask left it where it was, and asking it every second
		// would run git status of a broken repository forever.
		due := rs.info == nil || u.poked ||
			stamp != rs.stamp && (!rs.failed || now.Sub(rs.at) >= gitWorkingStep) ||
			u.working && now.Sub(rs.at) >= gitWorkingStep || now.Sub(rs.at) >= gitIdleStep
		if !due || rs.slow >= 2 && !u.poked {
			continue
		}
		g.refresh(rs, stamp, now)
	}

	changed := false
	for _, pd := range panes {
		var info *proto.GitInfo
		if rs := work[roots[pd.p]]; rs != nil {
			info = rs.info
		}
		pd.p.mu.Lock()
		if pd.p.info.Git != info {
			pd.p.info.Git = info
			changed = true
		}
		pd.p.mu.Unlock()
	}
	if changed {
		g.d.changed()
	}
}

// repoOf returns the worktree holding dir, "" Root for none, asking git
// when it was never asked, or not for a while, or again is set.
func (g *gitFollow) repoOf(dir string, now time.Time, again bool) git.Repo {
	g.mu.Lock()
	dr, ok := g.dirs[dir]
	g.mu.Unlock()
	// A directory comes into a repository by git init, and out of one as
	// a worktree goes: rarely, so it's asked again only now and then.
	stale := now.Sub(dr.at) > 5*time.Minute || dr.repo.Root == "" && now.Sub(dr.at) > 30*time.Second
	if ok && !stale && !again {
		return dr.repo
	}
	ctx, cancel := context.WithTimeout(context.Background(), gitTimeout)
	defer cancel()
	r, err := git.Open(ctx, dir)
	if err != nil {
		// A directory no worktree holds is the common case — a pane in a
		// plain folder — and is no failure; a git that cannot be read is,
		// and the pane's worktree would never be followed, with no word
		// why: said once per asking, as the status's own failures are.
		if !git.NoWorktree(err) {
			g.d.log.Printf("git of %s: %v", dir, err)
		}
		r = git.Repo{}
	}
	g.mu.Lock()
	if len(g.dirs) > 512 {
		g.dirs = map[string]dirRepo{}
	}
	g.dirs[dir] = dirRepo{repo: r, at: now}
	g.mu.Unlock()
	return r
}

// refresh finds a worktree's status anew. The try counts — a worktree's
// status is not asked again the next second because one ask failed — but
// the stamp is the one a status answered for: a failed ask took none, or
// the last good numbers would stand as the worktree's own.
func (g *gitFollow) refresh(rs *repoStatus, stamp string, now time.Time) {
	ctx, cancel := context.WithTimeout(context.Background(), gitTimeout)
	defer cancel()
	st, err := rs.repo.Status(ctx)
	rs.at = now
	if err != nil {
		rs.failed = true
		switch {
		case errors.Is(err, context.DeadlineExceeded):
			rs.slow++
			g.d.log.Printf("git status of %s took over %v", rs.repo.Root, gitTimeout)
		case !git.NoWorktree(err):
			// A worktree that is there but cannot be read is a failure to
			// say, as finding it is: the pane keeps the numbers it last
			// showed, and nothing would say why they never move again.
			g.d.log.Printf("git status of %s: %v", rs.repo.Root, err)
		}
		return
	}
	rs.stamp = stamp
	rs.failed = false
	rs.slow = 0
	info := gitInfoOf(rs.repo, st)
	if rs.info == nil || *rs.info != *info {
		rs.info = info
	}
	if rs.info.Branch != "" {
		// The branch's ref joins the stamp once the branch is known.
		rs.stamp = rs.repo.Stamp(st.Branch)
	}
}

func gitInfoOf(r git.Repo, st git.Status) *proto.GitInfo {
	return &proto.GitInfo{
		Root: r.Root, Branch: st.Branch, Head: st.Head, Upstream: st.Upstream,
		Ahead: st.Ahead, Behind: st.Behind, Default: r.DefaultBranch(),
		Files: st.Files, Added: st.Added, Removed: st.Removed,
		AddedSubrepos: st.AddedSubrepos, AddedSubrepoLines: st.AddedSubrepoLines,
		State: st.State,
	}
}

// snapshot starts a pane's turn: a snapshot of its worktree as its agent
// starts working, which its changes since are of. A turn that started
// later stands.
func (g *gitFollow) snapshot(p *pane, dir string, at time.Time) {
	if g == nil || dir == "" || !settings.Load().GitStatus {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	r, err := git.Open(ctx, dir)
	if err != nil {
		// The same split as repoOf's: a directory no worktree holds is
		// no failure to say; a git that cannot be read is, and the
		// turn's changes would show as none, with no word why.
		if !git.NoWorktree(err) {
			g.d.log.Printf("snapshot of %s: %v", dir, err)
		}
		return
	}
	tree, err := r.Snapshot(ctx)
	if err != nil {
		g.d.log.Printf("snapshot of %s: %v", r.Root, err)
		return
	}
	p.mu.Lock()
	if p.info.Turn == nil || p.info.Turn.At < at.UnixMilli() {
		p.info.Turn = &proto.Turn{Tree: tree, Root: r.Root, At: at.UnixMilli()}
	}
	p.mu.Unlock()
	g.d.changed()
}

// sameDir reports whether a and b refer to the same directory, resolving
// symlinks when needed.
func sameDir(a, b string) bool {
	a, b = filepath.Clean(a), filepath.Clean(b)
	if proto.Within(a, b) && proto.Within(b, a) {
		return true
	}
	if ra, err := filepath.EvalSymlinks(a); err == nil {
		a = ra
	}
	if rb, err := filepath.EvalSymlinks(b); err == nil {
		b = rb
	}
	return proto.Within(a, b) && proto.Within(b, a)
}

// gitOf returns a pane's worktree (or wantDir's, when set) and the revision of
// a base in it, with what it is to show (git.Repo.Base).
func (d *Daemon) gitOf(ctx context.Context, ref, base, wantDir string) (*pane, git.Repo, string, string, error) {
	var pn *pane
	var dir string
	var turn *proto.Turn
	if ref != "" {
		pn = d.findPane(ref)
		if pn == nil {
			return nil, git.Repo{}, "", "", fmt.Errorf("no session or pane %q", ref)
		}
		pn.mu.Lock()
		dir, turn = pn.info.WorkDir(), pn.info.Turn
		pn.mu.Unlock()
	}
	if strings.TrimSpace(wantDir) != "" {
		dir = hostPath(wantDir, dir)
	}
	if dir == "" {
		return nil, git.Repo{}, "", "", errors.New("no session, pane or directory")
	}
	tree := ""
	if base == git.BaseTurn {
		if turn == nil {
			return nil, git.Repo{}, "", "", errors.New("the pane's agent hasn't started a turn")
		}
		if strings.TrimSpace(wantDir) != "" && !sameDir(dir, turn.Root) {
			return nil, git.Repo{}, "", "", errors.New("the pane's turn is of another worktree")
		}
		// The turn's worktree, where the agent worked then.
		dir, tree = turn.Root, turn.Tree
	}
	r, err := git.Open(ctx, dir)
	if err != nil {
		return nil, git.Repo{}, "", "", err
	}
	rev, name, err := r.Base(ctx, base, tree)
	return pn, r, rev, name, err
}

// gitRepos lists nested git repositories under p.Dir (excluding p.Dir itself).
func (d *Daemon) gitRepos(p proto.GitReposParams) (proto.GitRepos, error) {
	if strings.TrimSpace(p.Dir) == "" {
		return proto.GitRepos{}, nil
	}
	dir := hostPath(p.Dir, "")
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		dir = real
	}
	clean := filepath.Clean(dir)
	// Never scan a filesystem root or the home directory itself (which is huge
	// and, on macOS, holds protected folders).
	if clean == "" || filepath.Dir(clean) == clean {
		return proto.GitRepos{}, nil
	}
	if home := proto.Home(); home != "" && sameDir(clean, home) {
		return proto.GitRepos{}, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	rels, err := git.Subrepos(ctx, clean)
	if err != nil {
		return proto.GitRepos{}, err
	}
	parentRoot := ""
	if pr, err := git.Open(ctx, clean); err == nil {
		parentRoot = pr.Root
	}
	const maxRepos = 64
	repos := make([]proto.GitRepo, 0, min(len(rels), maxRepos))
	for _, rel := range rels {
		if len(repos) >= maxRepos {
			break
		}
		full := filepath.Join(clean, filepath.FromSlash(rel))
		r, err := git.Open(ctx, full)
		if err != nil || r.Root == "" || parentRoot != "" && sameDir(r.Root, parentRoot) {
			continue
		}
		// Ensure full really is the worktree root (e.g. a bogus empty .git dir
		// would resolve to an enclosing repository).
		if !sameDir(r.Root, full) {
			continue
		}
		repos = append(repos, proto.GitRepo{
			Root:    r.Root,
			Rel:     rel,
			Branch:  r.Branch(),
			Default: r.DefaultBranch(),
		})
	}
	return proto.GitRepos{Repos: repos}, nil
}

// gitStatus returns the status of a repository (used when viewing a nested
// repository selected in the sidebar), cached by git directory stamp.
func (d *Daemon) gitStatus(p proto.GitParams) (proto.GitInfo, error) {
	var dir string
	if p.Pane != "" {
		if pn := d.findPane(p.Pane); pn != nil {
			pn.mu.Lock()
			dir = pn.info.WorkDir()
			pn.mu.Unlock()
		}
	}
	if strings.TrimSpace(p.Dir) != "" {
		dir = hostPath(p.Dir, dir)
	}
	if dir == "" {
		return proto.GitInfo{}, errors.New("no directory")
	}
	var cached subRepoStatus
	var ok bool
	if d.git != nil {
		d.git.subMu.Lock()
		cached, ok = d.git.subs[dir]
		d.git.subMu.Unlock()
	}
	now := time.Now()
	r := cached.repo
	branch := ""
	if cached.info != nil {
		branch = cached.info.Branch
	}
	if ok && r.Root != "" && cached.info != nil && !cached.at.IsZero() {
		stamp := r.Stamp(branch)
		if stamp == cached.stamp && (now.Sub(cached.at) < gitWorkingStep || cached.slow >= 2) {
			return *cached.info, nil
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), gitTimeout)
	defer cancel()
	if r.Root == "" || !ok || cached.at.IsZero() || now.Sub(cached.at) > 5*time.Minute {
		opened, err := git.Open(ctx, dir)
		if err != nil {
			return proto.GitInfo{}, err
		}
		if r.Root != opened.Root {
			branch = ""
			cached.info = nil
		}
		r = opened
	}
	stamp := r.Stamp(branch)
	st, err := r.Status(ctx)
	if err != nil {
		if d.git != nil {
			cached.repo, cached.at = r, now
			if errors.Is(err, context.DeadlineExceeded) {
				cached.slow++
			}
			d.git.storeSub(dir, cached)
		}
		return proto.GitInfo{}, err
	}
	info := gitInfoOf(r, st)
	if info.Branch != "" {
		stamp = r.Stamp(info.Branch)
	}
	if d.git != nil {
		d.git.storeSub(dir, subRepoStatus{repo: r, info: info, stamp: stamp, at: now})
	}
	return *info, nil
}

func (g *gitFollow) storeSub(dir string, rs subRepoStatus) {
	g.subMu.Lock()
	if g.subs == nil || len(g.subs) > 64 {
		g.subs = map[string]subRepoStatus{}
	}
	g.subs[dir] = rs
	g.subMu.Unlock()
}

// gitChanges returns the files changed in a pane's worktree since a base.
func (d *Daemon) gitChanges(p proto.GitParams) (proto.GitChanges, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, r, rev, name, err := d.gitOf(ctx, p.Pane, p.Base, p.Dir)
	if err != nil {
		return proto.GitChanges{}, err
	}
	files, err := r.Changes(ctx, rev, "")
	if err != nil {
		return proto.GitChanges{}, err
	}
	res := proto.GitChanges{
		Root: r.Root, BaseName: name, Branch: r.Branch(), Default: r.DefaultBranch(),
		Files: make([]proto.GitFile, 0, len(files)),
	}
	for _, f := range files {
		res.Files = append(res.Files, proto.GitFile{
			Path: f.Path, OldPath: f.OldPath, Status: f.Status,
			Added: f.Added, Removed: f.Removed, Binary: f.Binary, Subrepo: f.Subrepo,
		})
	}
	return res, nil
}

// gitText returns a file's text in a base and now.
func (d *Daemon) gitText(p proto.GitParams) (proto.GitText, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_, r, rev, _, err := d.gitOf(ctx, p.Pane, p.Base, p.Dir)
	if err != nil {
		return proto.GitText{}, err
	}
	t, err := r.FileText(ctx, rev, p.Path, p.OldPath)
	if err != nil {
		return proto.GitText{}, err
	}
	if p.Known != "" && p.Known == t.Hash {
		return proto.GitText{Hash: t.Hash, Same: true}, nil
	}
	return proto.GitText{Old: t.Old, New: t.New, Hash: t.Hash, Binary: t.Binary, Large: t.Large, Patch: t.Patch}, nil
}

// gitRevert writes a file changed since a base back as it was in part:
// only while no agent works in its worktree, whose edits it would race,
// and only a file the base's diff shows, as it was when shown. It returns
// the hash of what it wrote.
func (d *Daemon) gitRevert(p proto.GitWriteParams) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_, r, rev, _, err := d.gitOf(ctx, p.Pane, p.Base, p.Dir)
	if err != nil {
		return "", err
	}
	d.mu.Lock()
	for _, o := range d.panes {
		o.mu.Lock()
		wd := o.info.WorkDir()
		busy := o.info.Status == proto.Working && wd != "" && (proto.Within(wd, r.Root) || proto.Within(r.Root, wd))
		o.mu.Unlock()
		if busy {
			d.mu.Unlock()
			return "", errors.New("an agent is working in this worktree: wait for it to finish")
		}
	}
	d.mu.Unlock()
	changed, err := r.Changed(ctx, rev, p.Path)
	if err != nil {
		return "", err
	}
	if !changed {
		return "", fmt.Errorf("%s has no changes to revert", p.Path)
	}
	if err := r.Revert(ctx, rev, p.Path, p.OldPath, p.Hash, p.Text); err != nil {
		return "", err
	}
	// The panes of the file's worktree show their changes anew, as with
	// a file written: a refresh is asked of a pane's own directory,
	// which the worktree's root is not.
	d.pokeAt(filepath.Join(r.Root, filepath.FromSlash(p.Path)))
	return git.Hash([]byte(p.Text)), nil
}

// gitPatch returns a pane's worktree's changes since a base as git diff
// prints them.
func (d *Daemon) gitPatch(p proto.GitParams) (proto.ReadResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, r, rev, _, err := d.gitOf(ctx, p.Pane, p.Base, p.Dir)
	if err != nil {
		return proto.ReadResult{}, err
	}
	var paths []string
	if p.Path != "" {
		paths = append(paths, strings.TrimPrefix(p.Path, "./"))
	}
	text, err := r.Patch(ctx, rev, "", paths...)
	return proto.ReadResult{Text: text}, err
}
