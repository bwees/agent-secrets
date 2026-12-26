package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"syscall"

	"github.com/bwees/agent-secrets/internal/activation"
	"github.com/bwees/agent-secrets/internal/caller"
	"github.com/bwees/agent-secrets/internal/secrets"
	"github.com/bwees/agent-secrets/internal/server"
	"github.com/bwees/agent-secrets/internal/token"
)

const (
	sshSocket  = "ssh"
	readSocket = "read"

	exitError  = 1
	exitDenied = 3

	usage = "usage: agent-secrets serve | set-token | read <socket> <reference>"
)

// The path is part of the program. If a caller could choose it, any process could start
// this program with its own rules and get the token's secrets.
var configPath = "/etc/agent-secrets/config.json"

type config struct {
	Callers  caller.Rules   `json:"callers"`
	SSHKeys  []string       `json:"sshKeys"`
	Readable secrets.Policy `json:"readable"`
}

func main() {
	err := run(os.Args[1:])
	switch {
	case errors.Is(err, server.ErrDenied):
		os.Exit(exitDenied)
	case err != nil:
		fmt.Fprintln(os.Stderr, err)
		os.Exit(exitError)
	}
}

func run(args []string) error {
	switch {
	case len(args) == 1 && args[0] == "serve":
		return serve(context.Background())
	case len(args) == 1 && args[0] == "set-token":
		return setToken(os.Stdin)
	case len(args) == 3 && args[0] == "read":
		return read(args[1], args[2])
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

	sshListener, err := activation.Listener(sshSocket)
	if err != nil {
		return err
	}
	readListener, err := activation.Listener(readSocket)
	if err != nil {
		return err
	}

	store := secrets.NewOnePassword(token.Load)
	keys := server.NewKeys()
	go keys.Load(ctx, store, cfg.SSHKeys)

	authorize := caller.Authorizer(cfg.Callers)
	failed := make(chan error)
	go func() { failed <- server.Serve(sshListener, authorize, keys.Handle) }()
	go func() { failed <- server.Serve(readListener, authorize, server.ReadHandler(store, cfg.Readable)) }()
	return <-failed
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

func read(socket, reference string) error {
	conn, err := net.Dial("unix", socket)
	if err != nil {
		return err
	}
	defer conn.Close()
	value, err := server.Read(conn, reference)
	if err != nil {
		return err
	}
	fmt.Println(value)
	return nil
}
