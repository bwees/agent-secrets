package server

import (
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
)

var ErrDenied = errors.New("the daemon refused this reference")

func Read(conn net.Conn, reference string) (string, error) {
	if _, err := fmt.Fprintln(conn, reference); err != nil {
		return "", err
	}
	reply, err := io.ReadAll(conn)
	if err != nil {
		return "", err
	}
	status, body, _ := strings.Cut(strings.TrimSuffix(string(reply), "\n"), "\n")
	switch status {
	case statusOK:
		return body, nil
	case statusDenied:
		return "", ErrDenied
	default:
		return "", fmt.Errorf("agent-secrets: %s", body)
	}
}
