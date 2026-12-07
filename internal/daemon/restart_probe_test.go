package daemon

import (
	"sync"
	"testing"

	"kero/internal/proto"
)

// Two clients restarting the same pane must not restore the old exit over
// the shell one of them started.
func TestConcurrentRestartsKeepTheRunningPane(t *testing.T) {
	for i := 0; i < 30; i++ {
		s := testPane(t)
		s.mu.Lock()
		s.info.Status = proto.Exited
		s.info.ExitCode = 3
		s.mu.Unlock()
		start := make(chan struct{})
		results := make(chan error, 2)
		var wg sync.WaitGroup
		for j := 0; j < 2; j++ {
			wg.Add(1)
			go func() { defer wg.Done(); <-start; results <- s.restart() }()
		}
		close(start)
		wg.Wait()
		s.mu.Lock()
		proc, status := s.proc, s.info.Status
		s.mu.Unlock()
		live := false
		if proc != nil {
			select {
			case <-proc.exited:
			default:
				live = true
			}
			proc.Kill()
			<-proc.exited
		}
		first, second := <-results, <-results
		if (first == nil) == (second == nil) {
			t.Fatalf("attempt %d: restart results = %v, %v; want one success", i, first, second)
		}
		if !live {
			t.Fatalf("attempt %d: restarted shell is not running", i)
		}
		if status == proto.Exited {
			t.Fatalf("attempt %d: live process marked exited", i)
		}
	}
}
