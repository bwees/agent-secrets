// Package caller decides if the process on the other end of a socket can use it.
package caller

import "errors"

var ErrNotAllowed = errors.New("the caller is not allowed")
