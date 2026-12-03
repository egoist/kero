//go:build darwin

package daemon

import (
	"os/exec"
	"syscall"
	"testing"
	"time"
)

// A group leader that ended and is not yet reaped is a zombie: the system
// still lists it, but nothing runs in its name. The member that goes on
// is what the pane's foreground is.
func TestGroupMemberSkipsAZombieLeader(t *testing.T) {
	// A shell in a group of its own starts a long sleep in that group
	// and ends; the test does not reap it, so it stays a zombie while
	// the sleep runs on.
	cmd := exec.Command("sh", "-c", "sleep 300 & exit 0")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pg := cmd.Process.Pid
	defer func() {
		syscall.Kill(-pg, syscall.SIGKILL)
		cmd.Process.Kill()
		cmd.Wait()
	}()
	deadline := time.Now().Add(5 * time.Second)
	for procState(pg) != szomb {
		if time.Now().After(deadline) {
			t.Fatalf("the leader %d did not end as a zombie: state %d", pg, procState(pg))
		}
		time.Sleep(10 * time.Millisecond)
	}
	// The sleep was forked before the shell ended, so it is in the group.
	deadline = time.Now().Add(5 * time.Second)
	for {
		pid, ok := groupMember(pg)
		if ok && pid != pg {
			if name := procName(pid); name != "sleep" {
				t.Fatalf("the live member of the group is %q (%d), want sleep", name, pid)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("groupMember of a zombie leader and a live sleep: %d, %v; want the sleep", pid, ok)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
