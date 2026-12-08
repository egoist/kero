//go:build darwin || linux

package daemon

import (
	"kero/internal/proto"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

// A split that loses its source pane while it starts — the pane closes in
// the window between the split's read of it and its install of the new
// pane — must be refused. The layout passes over a source pane it no
// longer holds, so a split that went on would sit the new pane in the
// session with no place drawn for it.
func TestSplitWhileItsSourcePaneClosesIsRefused(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the FIFO the split parks on is Unix's")
	}
	d := testDaemon(t)
	s := &session{id: "s1", focus: "a", layout: &proto.Layout{
		Row: true, Ratio: 0.5,
		A: &proto.Layout{Pane: "a"}, B: &proto.Layout{Pane: "b"},
	}}
	for _, id := range []string{"a", "b"} {
		p, err := newPane(d, "s1", proto.Pane{ID: id, URL: "http://example.com/" + id, Status: proto.Idle})
		if err != nil {
			t.Fatal(err)
		}
		s.panes = append(s.panes, p)
		d.panes[id] = p
	}
	t.Cleanup(func() {
		d.mu.Lock()
		panes := slices.Collect(maps.Values(d.panes))
		d.mu.Unlock()
		for _, p := range panes {
			if p.info.Browser() {
				continue
			}
			p.mu.Lock()
			proc := p.proc
			p.mu.Unlock()
			if proc != nil {
				proc.Kill()
				<-proc.exited
			}
			p.term.Close()
		}
	})
	d.sessions = []*session{s}

	// The next settings read parks on a FIFO: the split reaches it inside
	// startPane, after it has read the source pane and let the daemon's
	// lock go. While it sits there, the source pane closes.
	cfg := os.Getenv("KERO_CONFIG")
	fifo := filepath.Join(t.TempDir(), "config")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KERO_CONFIG", fifo)
	dir := t.TempDir()
	opened := make(chan struct{})
	release := make(chan struct{})
	werr := make(chan error, 1)
	go func() {
		// Parks until the split's read end opens; holding it open holds
		// the split's settings read. Let go, and the read takes an empty
		// file and its defaults.
		f, err := os.OpenFile(fifo, os.O_WRONLY, 0)
		if err != nil {
			werr <- err
			close(opened)
			return
		}
		close(opened)
		<-release
		f.Close()
		werr <- nil
	}()

	type splitResult struct {
		created proto.Session
		err     error
	}
	done := make(chan splitResult, 1)
	go func() {
		created, err := d.split(proto.CreateParams{Split: "a", Dir: dir})
		done <- splitResult{created, err}
	}()
	select {
	case <-opened:
	case <-time.After(10 * time.Second):
		t.Fatal("the split never reached its settings read")
	}
	if err := d.removePane("a"); err != nil {
		t.Fatalf("closing the source pane: %v", err)
	}
	// The rest of the split reads settings again; it goes back to the
	// file it came from rather than the FIFO, whose reader is gone.
	t.Setenv("KERO_CONFIG", cfg)
	close(release)
	if err := <-werr; err != nil {
		t.Fatalf("holding the settings read open: %v", err)
	}
	var r splitResult
	select {
	case r = <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("the split did not finish")
	}

	var ids []string
	for _, p := range s.panes {
		ids = append(ids, p.info.ID)
	}
	slices.Sort(ids)
	if r.err == nil {
		t.Fatalf("the split succeeded while its source pane closed: layout leaves %v, session panes %v", s.layout.Panes(), ids)
	}
	// Every pane has a place: a layout whose leaves are the session's
	// panes, or no layout at all for the one pane that takes it all.
	if s.layout == nil {
		if len(s.panes) > 1 {
			t.Fatalf("the refused split left %d panes with no layout", len(s.panes))
		}
	} else {
		leaves := s.layout.Panes()
		slices.Sort(leaves)
		if !slices.Equal(leaves, ids) {
			t.Fatalf("the refused split left the session inconsistent: layout leaves %v, session panes %v", leaves, ids)
		}
	}
	if !strings.Contains(r.err.Error(), "closed") {
		t.Fatalf("the refusal said %q", r.err.Error())
	}
	if len(d.panes) != 1 {
		t.Fatalf("the refused split left %d panes, want the one that was there", len(d.panes))
	}
}
