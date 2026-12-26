// Package activation takes over the sockets that the service manager opened for this process.
package activation

/*
#include <launch.h>
#include <stdlib.h>
*/
import "C"

import (
	"fmt"
	"net"
	"os"
	"syscall"
	"unsafe"
)

func Listener(name string) (net.Listener, error) {
	cName := C.CString(name)
	defer C.free(unsafe.Pointer(cName))

	var fds *C.int
	var count C.size_t
	if code := C.launch_activate_socket(cName, &fds, &count); code != 0 {
		return nil, fmt.Errorf("launchd socket %q: %w", name, syscall.Errno(code))
	}
	defer C.free(unsafe.Pointer(fds))
	if count != 1 {
		return nil, fmt.Errorf("launchd socket %q: got %d descriptors, want 1", name, count)
	}

	file := os.NewFile(uintptr(*fds), name)
	defer file.Close()
	return net.FileListener(file)
}
