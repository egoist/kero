package daemon

import (
	"io"
	"log"
	"os"
	"testing"
	"time"
)

// TestPaneExitHelper is run in a child test binary to give a pane a process
// that exits normally without depending on a shell being installed.
func TestPaneExitHelper(t *testing.T) {
	if os.Getenv("KERO_TEST_PANE_EXIT") == "1" {
		os.Exit(0)
	}
}

// A shell that exits normally is removed after exited clears its process. A
// restart in that window must be refused, not install a shell that the old
// exit then removes.
func TestRestartDuringNormalExitIsRefused(t *testing.T) {
	s := testPane(t)
	t.Cleanup(func() {
		s.mu.Lock()
		proc := s.proc
		s.mu.Unlock()
		if proc != nil {
			select {
			case <-proc.exited:
			default:
				proc.Kill()
				<-proc.exited
			}
		}
	})
	s.d.log = log.New(io.Discard, "", 0)
	s.d.panes = map[string]*pane{s.info.ID: s}

	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	proc, err := startPTY(ptyOptions{
		Path: exe,
		Args: []string{exe, "-test.run=^TestPaneExitHelper$"},
		Env:  append(os.Environ(), "KERO_TEST_PANE_EXIT=1"),
		Cols: s.info.Cols, Rows: s.info.Rows,
	})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-proc.exited:
	case <-time.After(10 * time.Second):
		proc.Kill()
		t.Fatal("the pane's process did not exit")
	}
	s.mu.Lock()
	s.proc = proc
	s.mu.Unlock()

	// removePane takes d.mu. Hold it so exited can clear s.proc and then
	// wait there, giving the restart a deterministic window.
	s.d.mu.Lock()
	done := make(chan struct{})
	go func() {
		s.exited(proc)
		close(done)
	}()
	deadline := time.Now().Add(5 * time.Second)
	for {
		s.mu.Lock()
		cleared := s.proc == nil
		s.mu.Unlock()
		if cleared {
			break
		}
		if time.Now().After(deadline) {
			s.d.mu.Unlock()
			t.Fatal("exited did not clear the pane's process")
		}
		time.Sleep(time.Millisecond)
	}

	if err := s.restart(); err == nil {
		s.d.mu.Unlock()
		t.Fatal("restart succeeded while the normal exit was removing the pane")
	}
	s.mu.Lock()
	next := s.proc
	s.mu.Unlock()
	if next != nil {
		s.d.mu.Unlock()
		next.Kill()
		<-next.exited
		t.Fatal("the refused restart installed a process")
	}

	s.d.mu.Unlock()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the old exit did not finish")
	}
	if got := s.d.panes[s.info.ID]; got != nil {
		t.Fatal("the normally exited pane was not removed")
	}
}
