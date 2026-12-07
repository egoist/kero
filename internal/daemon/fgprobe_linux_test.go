//go:build linux

package daemon

import (
	"bytes"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// groupMember is the question tick asks of a foreground job: is there
// still a process in this group, and which one.
func TestGroupMember(t *testing.T) {
	pgid, err := syscall.Getpgid(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	if pid, ok := groupMember(pgid); !ok || pid == 0 {
		t.Fatalf("the test's own group: %d, %v", pid, ok)
	}
	if _, ok := groupMember(1 << 22); ok {
		t.Fatal("a group that is not there reads as alive")
	}
	// A process in a group of its own: its own pid while it runs, none
	// after it ends.
	cmd := exec.Command("sleep", "30")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pg := cmd.Process.Pid
	defer cmd.Process.Kill()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if pid, ok := groupMember(pg); ok {
			if pid != pg {
				t.Fatalf("the member of the group of one process: %d, want %d", pid, pg)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the group of the process that runs does not read as alive")
		}
		time.Sleep(10 * time.Millisecond)
	}
	cmd.Process.Kill()
	cmd.Wait()
	deadline = time.Now().Add(5 * time.Second)
	for {
		if _, ok := groupMember(pg); !ok {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the group of a process that ended still reads as alive")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// procStateLetter reads the state letter of /proc/pid/stat, 0 when it
// cannot be read.
func procStateLetter(pid int) byte {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return 0
	}
	i := bytes.LastIndexByte(b, ')')
	if i < 0 {
		return 0
	}
	f := strings.Fields(string(b[i+1:]))
	if len(f) == 0 || f[0] == "" {
		return 0
	}
	return f[0][0]
}

// A group leader that ended and is not yet reaped is a zombie: /proc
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
	for procStateLetter(pg) != 'Z' {
		if time.Now().After(deadline) {
			t.Fatalf("the leader %d did not end as a zombie: state %q", pg, procStateLetter(pg))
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
