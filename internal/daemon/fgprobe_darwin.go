//go:build darwin

package daemon

import (
	"syscall"

	"golang.org/x/sys/unix"
)

// groupMember returns a live process of the group pg: the leader's pid
// when it is alive, else any member's. A pipeline's leader going first
// does not end the group, and a leader that ended but is not yet reaped
// is a zombie, not what runs: the member that goes on is. The group's
// existence is asked cheaply first (kill -pg, 0), and the process table
// is read only when the leader is gone, to find a member.
func groupMember(pg int) (int, bool) {
	if pg <= 0 {
		return 0, false
	}
	if err := syscall.Kill(-pg, 0); err != nil {
		return 0, false
	}
	if procLive(pg) {
		return pg, true
	}
	// The leader is gone: a member of the group is what runs now. The
	// table is read for the group's id, e_pgid.
	kps, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		return pg, true
	}
	for _, kp := range kps {
		if kp.Proc.P_stat == szomb {
			continue
		}
		if kp.Eproc.Pgid == int32(pg) {
			return int(kp.Proc.P_pid), true
		}
	}
	return pg, true
}
