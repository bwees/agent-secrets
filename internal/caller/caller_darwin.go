// Package caller decides if the process on the other end of a socket can use it.
package caller

import (
	"errors"
	"fmt"
	"net"
	"strings"

	"golang.org/x/sys/unix"
)

const launchdPID = 1

var ErrNotAllowed = errors.New("the calling app is not allowed")

// Rules lists the allowed apps.
type Rules []App

type App struct {
	Identifier string `json:"identifier"`
	TeamID     string `json:"teamId"`
}

func (a App) requirement() string {
	return fmt.Sprintf(
		`(anchor apple generic and identifier "%s" and certificate leaf[subject.OU] = "%s")`,
		a.Identifier, a.TeamID,
	)
}

// Authorizer returns a check that passes only when an allowed app is the top-level
// ancestor of the caller. An allowed app in the middle of the chain is not sufficient,
// because any shell can start one as a child.
func Authorizer(allowed Rules) func(*net.UnixConn) (string, error) {
	requirements := make([]string, len(allowed))
	for i, app := range allowed {
		requirements[i] = app.requirement()
	}
	requirement := strings.Join(requirements, " or ")

	return func(conn *net.UnixConn) (string, error) {
		pid, err := peerPID(conn)
		if err != nil {
			return "", err
		}
		app, err := topLevelAncestor(pid, parentPID)
		if err != nil {
			return "", err
		}
		description := fmt.Sprintf("%s[%d] from %s[%d]", processName(pid), pid, processName(app), app)
		if !signatureMatches(app, requirement) {
			return description, ErrNotAllowed
		}
		return description, nil
	}
}

func topLevelAncestor(pid int, parentOf func(int) (int, error)) (int, error) {
	for {
		parent, err := parentOf(pid)
		if err != nil {
			return 0, err
		}
		if parent <= launchdPID {
			return pid, nil
		}
		pid = parent
	}
}

func peerPID(conn *net.UnixConn) (int, error) {
	raw, err := conn.SyscallConn()
	if err != nil {
		return 0, err
	}
	var pid int
	var optErr error
	err = raw.Control(func(fd uintptr) {
		pid, optErr = unix.GetsockoptInt(int(fd), unix.SOL_LOCAL, unix.LOCAL_PEERPID)
	})
	return pid, errors.Join(err, optErr)
}

func parentPID(pid int) (int, error) {
	process, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if err != nil {
		return 0, fmt.Errorf("process %d: %w", pid, err)
	}
	return int(process.Eproc.Ppid), nil
}

func processName(pid int) string {
	process, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if err != nil {
		return "unknown"
	}
	return unix.ByteSliceToString(process.Proc.P_comm[:])
}
