//go:build darwin || linux

package daemon

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"kero/internal/proto"
)

// The state is restored under the daemon's lock: the network listeners
// are up before the restore, and a client that connects then reads the
// state as it is restored.
func TestRestoreWhileState(t *testing.T) {
	d := testDaemon(t)
	saved := savedState{Version: 2, Projects: d.projects, Sessions: []savedSession{{
		ID: "s1", Project: "pr", Name: "s1",
		Panes: []savedPane{{ID: "p1", Dir: d.dir, Cols: 80, Rows: 24}},
	}}}
	data, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(d.statePath(), data, 0o600); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		d.restore()
	}()
	go func() {
		defer wg.Done()
		for range 200 {
			d.state()
		}
	}()
	wg.Wait()
	if len(d.sessions) != 1 || len(d.sessions[0].panes) != 1 {
		t.Fatalf("restored %d sessions", len(d.sessions))
	}
}

// A session's zoomed pane is its layout's and focus's too: a daemon
// restart — the remote-restart update's, which restores on purpose —
// unzoomed every session, with nothing said.
func TestRestoreKeepsTheZoom(t *testing.T) {
	d := testDaemon(t)
	saved := savedState{Version: 2, Projects: d.projects, Sessions: []savedSession{{
		ID: "s1", Project: "pr", Name: "s1", Zoomed: "p2",
		Panes: []savedPane{
			{ID: "p1", Dir: d.dir, Cols: 80, Rows: 24},
			{ID: "p2", Dir: d.dir, Cols: 80, Rows: 24},
		},
	}}}
	data, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(d.statePath(), data, 0o600); err != nil {
		t.Fatal(err)
	}
	d.restore()
	if len(d.sessions) != 1 {
		t.Fatalf("restored %d sessions", len(d.sessions))
	}
	if got := d.sessions[0].zoomed; got != "p2" {
		t.Errorf("the zoomed pane after the restore: %q, want p2", got)
	}
	// A zoomed pane that did not come back is no pane to zoom.
	d2 := testDaemon(t)
	saved.Sessions[0].Zoomed = "gone"
	data, _ = json.Marshal(saved)
	os.WriteFile(d2.statePath(), data, 0o600)
	d2.restore()
	if got := d2.sessions[0].zoomed; got != "" {
		t.Errorf("the zoom of a pane that is not there: %q", got)
	}
}

// A restored pane is marked for the save of its history before its shell
// starts: the pump that reads the shell's output marks it under the
// pane's lock, and the mark written after the start raced it.
func TestRestoredPaneIsMarkedBeforeItsShell(t *testing.T) {
	d := testDaemon(t)
	saved := savedState{Version: 2, Projects: d.projects, Sessions: []savedSession{{
		ID: "s1", Project: "pr", Name: "s1",
		Panes: []savedPane{{ID: "p1", Dir: d.dir, Cols: 80, Rows: 24}},
	}}}
	data, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(d.statePath(), data, 0o600); err != nil {
		t.Fatal(err)
	}
	d.restore()
	if d.findPane("p1") == nil {
		t.Fatal("p1 was not restored")
	}
	// The shell's prompt comes as output, which marks the pane under its
	// lock: the restore's mark, written after the shell started, raced
	// the pump's, and `go test -race` says so.
	time.Sleep(time.Second)
}

// A pane whose directory cannot be looked into is not restored in the
// home directory: the user's commands would run in the wrong place, and
// nothing said why.
func TestRestoreKeepsAPaneOutOfTheHomeDirectory(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root looks into every directory")
	}
	d := testDaemon(t)
	// A directory that is there and cannot be looked into: what is in
	// it cannot be reached, and the look says so.
	closed := filepath.Join(d.dir, "closed")
	if err := os.Mkdir(closed, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(closed, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(closed, 0o700) })
	saved := savedState{Version: 2, Projects: d.projects, Sessions: []savedSession{{
		ID: "s1", Project: "pr", Name: "s1",
		Panes: []savedPane{{ID: "p1", Dir: filepath.Join(closed, "sub"), Cols: 80, Rows: 24}},
	}}}
	data, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(d.statePath(), data, 0o600); err != nil {
		t.Fatal(err)
	}
	d.restore()
	if p := d.findPane("p1"); p != nil && p.info.Dir == proto.Home() {
		t.Errorf("the pane was restored in the home directory: %q", p.info.Dir)
	}
}

// A pane that did not come back with the others is saved again, so the
// next daemon can try it.
func TestRestoreKeepsThePaneItDidNotStart(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root looks into every directory")
	}
	d := testDaemon(t)
	closed := filepath.Join(d.dir, "closed")
	if err := os.Mkdir(closed, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(closed, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(closed, 0o700) })
	badDir := filepath.Join(closed, "sub")
	saved := savedState{Version: 2, Projects: d.projects, Sessions: []savedSession{{
		ID: "s1", Project: "pr", Name: "s1",
		Panes: []savedPane{
			{ID: "p1", Dir: d.dir, Cols: 80, Rows: 24},
			{ID: "p2", Dir: badDir, Cols: 80, Rows: 24},
		},
	}}}
	data, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(d.statePath(), data, 0o600); err != nil {
		t.Fatal(err)
	}
	d.restore()
	if p := d.findPane("p2"); p != nil && p.info.Dir == proto.Home() {
		t.Fatalf("the pane was restored in the home directory: %q", p.info.Dir)
	}
	if d.findPane("p1") == nil {
		t.Fatal("the working pane did not come back")
	}
	d.saveState()
	data, err = os.ReadFile(d.statePath())
	if err != nil {
		t.Fatal(err)
	}
	var st savedState
	if err := json.Unmarshal(data, &st); err != nil {
		t.Fatal(err)
	}
	if len(st.Sessions) != 1 || len(st.Sessions[0].Panes) != 2 {
		t.Fatalf("saved panes %+v, want both panes kept", st.Sessions)
	}
	var dirs []string
	for _, sp := range st.Sessions[0].Panes {
		dirs = append(dirs, sp.Dir)
	}
	if !slices.Contains(dirs, badDir) {
		t.Errorf("the pane that did not start was dropped: %v", dirs)
	}
}

// Removing the last live pane of a partially restored session must not
// drop the panes that did not come back this start: they stay saved for
// the next daemon, and the session is written once.
func TestRestoreKeepsTheLostPaneWhenTheLastLivePaneCloses(t *testing.T) {
	d := testDaemon(t)
	file := filepath.Join(d.dir, "took-its-place")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	saved := savedState{Version: 2, Projects: d.projects, Sessions: []savedSession{{
		ID: "s1", Project: "pr", Name: "s1", Focus: "p1",
		Panes: []savedPane{
			{ID: "p1", Dir: d.dir, Cols: 80, Rows: 24},
			{ID: "p2", Dir: file, Cols: 80, Rows: 24},
		},
	}}}
	data, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(d.statePath(), data, 0o600); err != nil {
		t.Fatal(err)
	}
	d.restore()
	if d.findPane("p1") == nil {
		t.Fatal("the working pane did not come back")
	}
	if d.findPane("p2") != nil {
		t.Fatal("the pane whose directory is a file came back")
	}
	if err := d.removePane("p1"); err != nil {
		t.Fatalf("removePane: %v", err)
	}
	d.saveState()
	data, err = os.ReadFile(d.statePath())
	if err != nil {
		t.Fatal(err)
	}
	var st savedState
	if err := json.Unmarshal(data, &st); err != nil {
		t.Fatal(err)
	}
	if len(st.Sessions) != 1 {
		t.Fatalf("saved sessions = %d (%+v), want 1", len(st.Sessions), st.Sessions)
	}
	got := st.Sessions[0]
	if got.ID != "s1" || got.Project != "pr" || got.Name != "s1" {
		t.Errorf("saved session metadata = %+v, want s1/pr/s1", got)
	}
	if got.Focus != "" {
		t.Errorf("saved focus = %q, want cleared after live pane closed", got.Focus)
	}
	if len(got.Panes) != 1 || got.Panes[0].ID != "p2" || got.Panes[0].Dir != file {
		t.Fatalf("saved panes = %+v, want only p2 in %s", got.Panes, file)
	}
}

// A regular file sits where the pane's directory was: the look answers,
// and it says no folder. A shell in the home directory would run the
// user's commands in the wrong place, so the pane is not restored, as
// for a directory it cannot look into.
func TestRestoreKeepsAPaneOutOfAFileWhereItsDirectoryWas(t *testing.T) {
	d := testDaemon(t)
	file := filepath.Join(d.dir, "took-its-place")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	saved := savedState{Version: 2, Projects: d.projects, Sessions: []savedSession{{
		ID: "s1", Project: "pr", Name: "s1",
		Panes: []savedPane{{ID: "p1", Dir: file, Cols: 80, Rows: 24}},
	}}}
	data, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(d.statePath(), data, 0o600); err != nil {
		t.Fatal(err)
	}
	d.restore()
	if p := d.findPane("p1"); p != nil && p.info.Dir == proto.Home() {
		t.Errorf("the pane was restored in the home directory: %q", p.info.Dir)
	}
}
