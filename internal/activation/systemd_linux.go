package activation

import (
	"fmt"
	"net"

	"github.com/coreos/go-systemd/v22/activation"
)

func Listener(name string) (net.Listener, error) {
	listeners, err := activation.ListenersWithNames()
	if err != nil {
		return nil, err
	}
	if count := len(listeners[name]); count != 1 {
		return nil, fmt.Errorf("systemd socket %q: got %d descriptors, want 1", name, count)
	}
	return listeners[name][0], nil
}
