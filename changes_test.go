package main

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"kero/internal/client"
	"kero/internal/git"
	"kero/internal/proto"
)

// Two hosts may have a worktree of the same path: their changes are not
// each other's, and the list of one is not the list of the other.
func TestChangesScopeByHost(t *testing.T) {
	a := testApp(t)
	s := &a.st.Sessions[0]
	s.Panes[0].Git = &proto.GitInfo{Root: "/tmp/demo", Branch: "main", Default: "main"}
	local := a.changesScopeOf(s)
	// A remote host with a worktree of the same path.
	h := &host{name: "box"}
	a.hosts = append(a.hosts, h)
	a.owner = map[string]*host{"a": h}
	remote := a.changesScopeOf(s)
	if local == remote {
		t.Fatalf("the changes of two hosts are one list: %q", local)
	}
}

// The diff of a file is asked of the pane that is in the worktree now: the
// one it was asked of before may be gone, with the session it was in.
func TestChangesPaneRefreshed(t *testing.T) {
	a := testApp(t)
	s := &a.st.Sessions[0]
	g := &proto.GitInfo{Root: "/tmp/demo", Branch: "main", Default: "main", Files: 1, Added: 10}
	s.Panes[0].Git = g
	a.toggleSide(sideChanges)
	ch := &a.side.changes
	scope := changesScope(&s.Panes[0], git.BaseHead)
	ch.base, ch.scope, ch.stamp = git.BaseHead, scope, gitStamp(g)
	ch.res = &proto.GitChanges{Root: "/tmp/demo", Files: []proto.GitFile{{Path: "a.go", Status: "modified", Added: 1}}}
	ch.fetched = time.Now()
	tt := ui.NewTester(a.view, 1280, 720)
	tt.Frame()
	tt.Frame()
	sf := ch.files[scope+"|a.go"]
	if sf == nil {
		t.Fatal("the file's diff was not asked for")
	}
	if sf.pane != "a" {
		t.Fatalf("the diff is of the pane %q", sf.pane)
	}
	// The session is closed and opened again: the pane is another.
	s.Panes[0].ID, s.Focus = "c", "c"
	tt.Frame()
	tt.Frame()
	if sf.pane != "c" {
		t.Fatalf("the diff is still of the pane %q", sf.pane)
	}
}

func TestChangesSubrepoPickerAndHideAdded(t *testing.T) {
	a := testApp(t)
	s := &a.st.Sessions[0]
	root := "/tmp/demo"
	sub := "/tmp/demo/sub"
	g := &proto.GitInfo{
		Root: root, Branch: "main", Default: "main",
		Files: 2, Added: 11, AddedSubrepos: 1, AddedSubrepoLines: 1,
	}
	s.Panes[0].Git, s.Panes[1].Git = g, g
	s.Panes[0].Dir = root
	s.Panes[0].Turn = &proto.Turn{Tree: "t1", Root: root, At: time.Now().UnixMilli()}
	a.toggleSide(sideChanges)

	ch := &a.side.changes
	ch.repos = map[string]*repoList{
		filesKey(a.local(), root): {
			repos:   []proto.GitRepo{{Root: sub, Rel: "sub", Branch: "feat", Default: "main"}},
			fetched: time.Now(),
		},
	}
	headScope := changesScope(&s.Panes[0], git.BaseHead)
	ch.base, ch.scope, ch.stamp = git.BaseHead, headScope, gitStamp(g)
	ch.res = &proto.GitChanges{
		Root: root,
		Files: []proto.GitFile{
			{Path: "main.go", Status: "modified", Added: 10},
			{Path: "sub", Status: "added", Added: 1, Subrepo: true},
		},
	}
	ch.fetched = time.Now()
	subScope := changesScopeRoot("", sub, git.BaseHead)
	ch.lists = map[string]*proto.GitChanges{
		subScope: {
			Root:    sub,
			Branch:  "feat",
			Default: "main",
			Files:   []proto.GitFile{{Path: "sub.go", Status: "modified", Added: 3}},
		},
	}

	tt := ui.NewTester(a.view, 1280, 720)
	tt.Frame()
	tt.Frame()
	for _, want := range []string{"demo (root)", "Last Turn", "main.go", "sub", "2 files"} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q; texts %q", want, tt.Texts())
		}
	}
	shot(t, tt, "subrepo-shown")

	// Hide added sub-repositories from the sidebar toggle.
	if err := tt.Click("Hide Added Sub-repositories"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if !a.set.HideAddedSubrepos {
		t.Fatal("HideAddedSubrepos did not turn on")
	}
	shot(t, tt, "subrepo-hidden")
	if tt.HasText("sub") || !tt.HasText("main.go") || !tt.HasText("1 file") {
		t.Errorf("sub was not hidden cleanly; texts %q", tt.Texts())
	}
	if sg := a.shownGit(g); sg.Files != 1 || sg.Added != 10 {
		t.Errorf("shownGit = %+v, want Files=1 Added=10", sg)
	}

	// When the only entry is an added sub-repo, show "No changes" and keep the toggle visible.
	ch.res = &proto.GitChanges{
		Root:  root,
		Files: []proto.GitFile{{Path: "sub", Status: "added", Added: 1, Subrepo: true}},
	}
	tt.Frame()
	tt.Frame()
	if !tt.HasText("No changes") {
		t.Errorf("expected No changes when only added subrepo exists; texts %q", tt.Texts())
	}
	if err := tt.Click("Show Added Sub-repositories"); err != nil {
		t.Fatalf("toggle button disappeared when list became empty: %v", err)
	}
	tt.Frame()
	if a.set.HideAddedSubrepos || !tt.HasText("sub") {
		t.Errorf("sub did not reappear after unhiding; texts %q", tt.Texts())
	}

	// Switch to the nested repository via the sidebar pop-up menu.
	r, ok := tt.Find("demo (root)")
	if !ok {
		t.Fatal("no repo picker trigger")
	}
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	shot(t, tt, "subrepo-menu")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()
	shot(t, tt, "subrepo-selected")
	if got := a.changesDir(s); got != sub {
		t.Fatalf("changesDir = %q, want %q", got, sub)
	}
	if got := a.changesScopeOf(s); got != subScope {
		t.Fatalf("changesScopeOf = %q, want %q", got, subScope)
	}
	if tt.HasText("Last Turn") {
		t.Error("parent's Last Turn base was offered for nested repository")
	}
	if !tt.HasText("sub.go") || !tt.HasText("Branch") {
		t.Errorf("nested repository changes did not render; texts %q", tt.Texts())
	}
	if sf := ch.files[subScope+"|sub.go"]; sf == nil || sf.dir != sub {
		t.Errorf("nested sideFile = %+v, want dir %q", sf, sub)
	}

	// Manual selection (from the Files tab) works even outside the scan list.
	deep := "/tmp/demo/a/b/c/d/e/deep"
	a.selectChangesRepo(s, deep)
	tt.Frame()
	if got := a.changesDir(s); got != deep {
		t.Errorf("manual selectChangesRepo changesDir = %q, want %q", got, deep)
	}

	// A plain workspace folder (not a git repo) displays a discovered sub-repo.
	a2 := testApp(t)
	s2 := &a2.st.Sessions[0]
	plain := "/tmp/plain"
	api := "/tmp/plain/api"
	s2.Panes[0].Dir, s2.Panes[0].Git = plain, nil
	a2.prefs.Side = sideChanges
	a2.side.changes.repos = map[string]*repoList{
		filesKey(a2.local(), plain): {
			repos:   []proto.GitRepo{{Root: api, Rel: "api", Branch: "main", Default: "main"}},
			fetched: time.Now(),
		},
	}
	a2.side.changes.lists = map[string]*proto.GitChanges{
		changesScopeRoot("", api, git.BaseHead): {Root: api, Files: []proto.GitFile{{Path: "srv.go", Status: "added", Added: 5}}},
	}
	tt2 := ui.NewTester(a2.view, 1280, 720)
	tt2.Frame()
	tt2.Frame()
	if tt2.HasText("Not a git repository") || !tt2.HasText("api") || !tt2.HasText("srv.go") {
		t.Errorf("plain folder subrepo did not render; texts %q", tt2.Texts())
	}

	// Settings search finds the new config key.
	if hits := searchResults("hide-added-subrepos", nil)["general"]; len(hits) == 0 {
		t.Errorf("settings search did not find hide-added-subrepos: %v", searchResults("hide-added-subrepos", nil))
	}
}

// Turning the picker back to the parent must also leave the child's
// turn, even while the parent list is still loading.
func TestChangesTurnFollowsSelectedRepo(t *testing.T) {
	a := testApp(t)
	s := &a.st.Sessions[0]
	root, sub := "/tmp/demo", "/tmp/demo/sub"
	s.Panes[0].Git = &proto.GitInfo{Root: root, Branch: "main"}
	s.Panes[1].Git = &proto.GitInfo{Root: sub, Branch: "topic"}
	s.Panes[1].Turn = &proto.Turn{Root: sub, Tree: "abc"}
	a.toggleSide(sideChanges)
	ch := &a.side.changes
	ch.repos = map[string]*repoList{
		filesKey(a.local(), root): {repos: []proto.GitRepo{{Root: sub, Rel: "sub"}}, fetched: time.Now()},
	}
	ch.base, ch.scope = git.BaseTurn, changesScope(&s.Panes[1], git.BaseTurn)
	ch.res = &proto.GitChanges{Root: sub, Files: []proto.GitFile{{Path: "child.go", Status: "modified"}}}
	a.selectChangesRepo(s, sub)
	tt := ui.NewTester(a.view, 1280, 720)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("child.go") || a.changesScopeOf(s) != ch.scope {
		t.Fatalf("missing child turn: %q", tt.Texts())
	}
	ch.focus = ch.files[ch.scope+"|child.go"]
	if ch.focus == nil {
		t.Fatal("missing child's diff")
	}
	if err := tt.Click("sub"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()
	want := changesScopeRoot("", root, git.BaseHead)
	if cf := a.side.cf; cf.active.Root != root || cf.scope != want || a.changesScopeOf(s) != want || a.changesDir(s) != root {
		t.Fatalf("after selecting parent: root %q, scope %q, texts %q", cf.active.Root, cf.scope, tt.Texts())
	}
	if tt.HasText("Last Turn") || tt.HasText("child.go") || ch.base != git.BaseHead || ch.focus != nil {
		t.Fatalf("child's turn still shown: %q", tt.Texts())
	}
	// A turn of the focused pane in another worktree must not mask
	// a matching one in the second pane.
	s.Panes[0].Turn = &proto.Turn{Root: root, Tree: "other"}
	a.selectChangesRepo(s, sub)
	ch.base = git.BaseTurn
	tt.Frame()
	if !tt.HasText("child.go") || a.side.cf.pane != &s.Panes[1] {
		t.Fatalf("missing sibling pane's matching turn: %q", tt.Texts())
	}
}

func TestChangesRepoUsesNewestBranch(t *testing.T) {
	a := testApp(t)
	h := a.local()
	here := &a.st.Sessions[0].Panes[0]
	root, sub := "/tmp/demo", "/tmp/demo/sub"
	here.Git = &proto.GitInfo{Root: root, Branch: "main"}
	ch := &a.side.changes
	now := time.Now()
	ch.repos = map[string]*repoList{
		filesKey(h, root): {repos: []proto.GitRepo{{Root: sub, Rel: "sub", Branch: "new", Default: "main"}}, fetched: now},
	}
	sg := &subGit{info: &proto.GitInfo{Root: sub, Branch: "old"}, fetched: now.Add(-time.Minute)}
	ch.subInfo = map[string]*subGit{filesKey(h, sub): sg}
	if got := a.changesRepos(h, here, root)[1]; got.Branch != "new" || got.Default != "main" {
		t.Errorf("stale status overrode the scan: %+v", got)
	}
	sg.info, sg.fetched = &proto.GitInfo{Root: sub, Head: "abcdef0"}, now.Add(time.Second)
	a.invalidateChanges()
	if got := a.changesRepos(h, here, root)[1]; got.Branch != "" || got.Default != "" {
		t.Errorf("detached status still shows the scanned branches: %+v", got)
	}
}

func TestChangesRejectsWrongWorktree(t *testing.T) {
	a := testApp(t)
	h := a.local()
	s := &a.st.Sessions[0]
	root, sub := "/tmp/demo", "/tmp/demo/sub"
	s.Panes[0].Git = &proto.GitInfo{Root: root}
	ch := &a.side.changes
	ch.scope = changesScopeRoot("", sub, git.BaseHead)
	ch.storeChanges(h, sub, &proto.GitChanges{Root: sub}, nil)
	if ch.lists[ch.scope] == nil {
		t.Fatal("did not cache a matching worktree")
	}
	ch.storeChanges(h, sub, &proto.GitChanges{Root: root}, nil)
	if ch.err == "" || ch.res != nil || ch.lists[ch.scope] != nil {
		t.Error("the parent's response or an old list was kept for the child")
	}

	// Reconnect to a daemon that predates Dir. It must not be sent
	// nested requests, even for a selection remembered from Files.
	a.selectChangesRepo(s, sub)
	h.cl = &client.Client{Welcome: proto.Welcome{Version: proto.Version}}
	if h.gitClient(sub) != nil || h.gitClient("") != h.cl || a.changesDir(s) != root {
		t.Error("an older kerod should only serve the pane's worktree")
	}
}

func TestChangesRefreshAndRevertKeepRequestedRepo(t *testing.T) {
	a := testApp(t)
	s := &a.st.Sessions[0]
	type request struct {
		method string
		args   json.RawMessage
	}
	calls := make(chan request, 4)
	cl, stop := projectClient(t, func(method string, raw json.RawMessage) (any, error) {
		calls <- request{method, raw}
		if method == "git.file" {
			return proto.GitText{New: "different\n"}, nil
		}
		return "hash", nil
	})
	defer stop()
	a.local().cl = cl
	sub := "/tmp/demo/sub"
	s.Panes[0].Turn = &proto.Turn{Root: sub, Tree: "abc"}
	scope := changesScope(&s.Panes[0], git.BaseTurn)
	files := []proto.GitFile{{Path: "a.go", Status: "modified", Added: 1, Removed: 1}}
	ch := &a.side.changes
	ch.base = git.BaseTurn
	sf := &sideFile{pane: "a", base: ch.base, dir: sub, root: sub, scope: scope, f: files[0]}
	ch.files = map[string]*sideFile{scope + "|a.go": sf}
	a.showText(sf, proto.GitText{Old: "old\n", New: "new\n", Hash: "shown"})

	// A refresh asks for the text even when the line counts stayed
	// the same. Rebuild immediately with another pane in this worktree
	// while the worker sends the request.
	a.invalidateChanges()
	for _, method := range []string{"git.file", "git.revert"} {
		a.syncFiles(nil, scope, &s.Panes[0], sub, "same", sub, files)
		if method == "git.revert" {
			a.writeBack(sf)
		}
		a.syncFiles(nil, scope, &s.Panes[1], "", "same", sub, files)
		select {
		case call := <-calls:
			var args proto.GitParams
			if err := json.Unmarshal(call.args, &args); err != nil {
				t.Fatal(err)
			}
			if call.method != method || args.Pane != "a" || args.Dir != sub || args.Base != git.BaseTurn || args.Path != "a.go" {
				t.Fatalf("expected %s in %s, got %s %s", method, sub, call.method, call.args)
			}
			sf.busy = false // no window to apply the answer
		case <-time.After(2 * time.Second):
			t.Fatalf("no %s request", method)
		}
	}
}
