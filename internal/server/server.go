// Package server answers SSH agent and secret requests from allowed callers.
package server

import (
	"context"
	"log/slog"
	"net"
)

type Store interface {
	Resolve(ctx context.Context, reference string) (string, error)
}

type Handler func(conn net.Conn, log *slog.Logger, allowed bool)

func Serve(listener net.Listener, authorize func(*net.UnixConn) (string, error), handle Handler) error {
	for {
		conn, err := listener.Accept()
		if err != nil {
			return err
		}
		go func() {
			defer conn.Close()
			caller, err := authorize(conn.(*net.UnixConn))
			log := slog.With("caller", caller)
			if err != nil {
				log.Warn("refused", "reason", err)
			}
			handle(conn, log, err == nil)
		}()
	}
}
