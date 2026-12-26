package server

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strings"
	"time"

	"github.com/bwees/agent-secrets/internal/secrets"
)

const (
	maxReferenceBytes = 4096
	readTimeout       = 30 * time.Second

	statusOK     = "ok"
	statusDenied = "denied"
	statusError  = "error"
)

func ReadHandler(store Store, policy secrets.Policy) Handler {
	return func(conn net.Conn, log *slog.Logger, allowed bool) {
		ctx, cancel := context.WithTimeout(context.Background(), readTimeout)
		defer cancel()
		conn.SetDeadline(time.Now().Add(readTimeout))

		line, err := bufio.NewReader(io.LimitReader(conn, maxReferenceBytes)).ReadString('\n')
		if err != nil {
			return
		}
		reference := strings.TrimSuffix(line, "\n")
		log = log.With("reference", reference)
		if !allowed || !policy.Allows(reference) {
			log.Warn("read refused")
			fmt.Fprintln(conn, statusDenied)
			return
		}
		value, err := store.Resolve(ctx, reference)
		if err != nil {
			log.Error("read failed", "error", err)
			fmt.Fprintf(conn, "%s\n%s\n", statusError, err)
			return
		}
		log.Info("read")
		fmt.Fprintf(conn, "%s\n%s\n", statusOK, value)
	}
}
