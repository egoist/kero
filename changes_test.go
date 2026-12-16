package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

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
