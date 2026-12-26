package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"syscall"

	"github.com/bwees/agent-secrets/internal/activation"
	"github.com/bwees/agent-secrets/internal/caller"
	"github.com/bwees/agent-secrets/internal/onepassword"
	"github.com/bwees/agent-secrets/internal/server"
	"github.com/bwees/agent-secrets/internal/token"
)

const (
	sshSocket = "ssh"

	usage = "usage: agent-secrets serve | set-token"
)

// The path is part of the program. If a caller could choose it, any process could start
// this program with its own rules and use the keys.
var configPath = "/etc/agent-secrets/config.json"

type config struct {
	Callers caller.Rules `json:"callers"`
	SSHKeys []string     `json:"sshKeys"`
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	switch {
	case len(args) == 1 && args[0] == "serve":
		return serve(context.Background())
	case len(args) == 1 && args[0] == "set-token":
		return setToken(os.Stdin)
	default:
		return errors.New(usage)
	}
}

func serve(ctx context.Context) error {
	// A core dump contains the token and the keys.
	if err := syscall.Setrlimit(syscall.RLIMIT_CORE, &syscall.Rlimit{}); err != nil {
		return err
	}

	raw, err := os.ReadFile(configPath)
	if err != nil {
		return err
	}
	var cfg config
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return err
	}

	listener, err := activation.Listener(sshSocket)
	if err != nil {
		return err
	}

	keys := server.NewKeys()
	go keys.Load(ctx, onepassword.New(token.Load), cfg.SSHKeys)

	return server.Serve(listener, caller.Authorizer(cfg.Callers), keys.Handle)
}

func setToken(input io.Reader) error {
	raw, err := io.ReadAll(input)
	if err != nil {
		return err
	}
	value := strings.TrimSpace(string(raw))
	if value == "" {
		return errors.New("pipe a service account token into this command")
	}
	return token.Save(value)
}
