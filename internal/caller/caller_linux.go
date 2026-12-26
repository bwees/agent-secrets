package caller

import (
	"errors"
	"fmt"
	"net"
	"os"
	"slices"
	"strings"

	"golang.org/x/sys/unix"
)

// Users can make their own units with any name, but only in user.slice.
const systemUnits = "0::/system.slice/"

// Rules lists the allowed systemd services.
type Rules []Service

type Service struct {
	Unit string `json:"unit"`
}

// Authorizer returns a check that passes only when the caller runs in an allowed system
// service. A process cannot leave the control group of its service without root.
func Authorizer(allowed Rules) func(*net.UnixConn) (string, error) {
	return func(conn *net.UnixConn) (string, error) {
		pid, err := peerPID(conn)
		if err != nil {
			return "", err
		}
		cgroup, err := os.ReadFile(fmt.Sprintf("/proc/%d/cgroup", pid))
		if err != nil {
			return "", err
		}
		description := fmt.Sprintf("process %d in %s", pid, strings.TrimSpace(string(cgroup)))
		if !slices.Contains(allowed, Service{Unit: systemUnit(string(cgroup))}) {
			return description, ErrNotAllowed
		}
		return description, nil
	}
}

func systemUnit(cgroup string) string {
	path, ok := strings.CutPrefix(strings.TrimSpace(cgroup), systemUnits)
	if !ok {
		return ""
	}
	unit, _, _ := strings.Cut(path, "/")
	return unit
}

func peerPID(conn *net.UnixConn) (int, error) {
	raw, err := conn.SyscallConn()
	if err != nil {
		return 0, err
	}
	var peer *unix.Ucred
	var optErr error
	err = raw.Control(func(fd uintptr) {
		peer, optErr = unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED)
	})
	if err := errors.Join(err, optErr); err != nil {
		return 0, err
	}
	return int(peer.Pid), nil
}
