package server

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
)

const (
	keyFormat     = "?ssh-format=openssh"
	loadRetryTime = time.Minute
)

var errReadOnly = errors.New("this agent is read-only")

type Keys struct {
	keyring agent.ExtendedAgent
}

func NewKeys() *Keys {
	return &Keys{keyring: agent.NewKeyring().(agent.ExtendedAgent)}
}

// Load tries each key until it succeeds, because the network can be down at boot.
func (k *Keys) Load(ctx context.Context, store Store, references []string) {
	for _, reference := range references {
		for {
			err := k.add(ctx, store, reference)
			if err == nil {
				slog.Info("loaded key", "reference", reference)
				break
			}
			slog.Error("key not loaded", "reference", reference, "error", err)
			time.Sleep(loadRetryTime)
		}
	}
}

func (k *Keys) add(ctx context.Context, store Store, reference string) error {
	pem, err := store.Resolve(ctx, reference+keyFormat)
	if err != nil {
		return err
	}
	key, err := ssh.ParseRawPrivateKey([]byte(pem))
	if err != nil {
		return err
	}
	return k.keyring.Add(agent.AddedKey{PrivateKey: key, Comment: reference})
}

func (k *Keys) Handle(conn net.Conn, log *slog.Logger, allowed bool) {
	if !allowed {
		return
	}
	if err := agent.ServeAgent(signOnly{k.keyring, log}, conn); err != nil && !errors.Is(err, io.EOF) {
		log.Warn("ssh connection failed", "error", err)
	}
}

type signOnly struct {
	agent.ExtendedAgent
	log *slog.Logger
}

func (s signOnly) SignWithFlags(key ssh.PublicKey, data []byte, flags agent.SignatureFlags) (*ssh.Signature, error) {
	s.log.Info("signed", "key", ssh.FingerprintSHA256(key))
	return s.ExtendedAgent.SignWithFlags(key, data, flags)
}

func (signOnly) Add(agent.AddedKey) error   { return errReadOnly }
func (signOnly) Remove(ssh.PublicKey) error { return errReadOnly }
func (signOnly) RemoveAll() error           { return errReadOnly }
func (signOnly) Lock([]byte) error          { return errReadOnly }
func (signOnly) Unlock([]byte) error        { return errReadOnly }
