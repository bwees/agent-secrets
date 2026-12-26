package server

import (
	"context"
	"crypto/ed25519"
	"encoding/pem"
	"errors"
	"log/slog"
	"net"
	"testing"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"

	"github.com/bwees/agent-secrets/internal/secrets"
)

type fakeStore map[string]string

func (f fakeStore) Resolve(_ context.Context, reference string) (string, error) {
	if value, ok := f[reference]; ok {
		return value, nil
	}
	return "", errors.New("not found")
}

func start(handle Handler, allowed bool) net.Conn {
	client, server := net.Pipe()
	go func() {
		defer server.Close()
		handle(server, slog.New(slog.DiscardHandler), allowed)
	}()
	return client
}

func TestReadHandler(t *testing.T) {
	handler := ReadHandler(
		fakeStore{"op://Agents/a/b": "secret", "op://Other/a/b": "hidden"},
		secrets.Policy{Vaults: []string{"Agents"}},
	)
	for _, test := range []struct {
		name, reference, want, wantErr string
		allowed                        bool
	}{
		{"permitted", "op://Agents/a/b", "secret", "", true},
		{"missing", "op://Agents/x/y", "", "agent-secrets: not found", true},
		{"other vault", "op://Other/a/b", "", ErrDenied.Error(), true},
		{"other app", "op://Agents/a/b", "", ErrDenied.Error(), false},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := Read(start(handler, test.allowed), test.reference)
			if got != test.want || (err == nil) != (test.wantErr == "") || (err != nil && err.Error() != test.wantErr) {
				t.Errorf("got %q, %v; want %q, %q", got, err, test.want, test.wantErr)
			}
		})
	}
}

func loadedKeys(t *testing.T) *Keys {
	t.Helper()
	_, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	block, err := ssh.MarshalPrivateKey(private, "")
	if err != nil {
		t.Fatal(err)
	}
	keys := NewKeys()
	keys.Load(t.Context(), fakeStore{"op://v/k/private key" + keyFormat: string(pem.EncodeToMemory(block))}, []string{"op://v/k/private key"})
	return keys
}

func TestKeysSignButStayReadOnly(t *testing.T) {
	client := agent.NewClient(start(loadedKeys(t).Handle, true))
	list, err := client.List()
	if err != nil || len(list) != 1 {
		t.Fatalf("got %d keys, %v; want 1", len(list), err)
	}
	signature, err := client.Sign(list[0], []byte("data"))
	if err != nil {
		t.Fatal(err)
	}
	if err := list[0].Verify([]byte("data"), signature); err != nil {
		t.Error(err)
	}
	if client.RemoveAll() == nil || client.Lock([]byte("x")) == nil {
		t.Error("a client changed the agent")
	}
}

func TestKeysRefuseOtherApps(t *testing.T) {
	client := agent.NewClient(start(loadedKeys(t).Handle, false))
	if list, err := client.List(); err == nil {
		t.Errorf("got %d keys, want an error", len(list))
	}
}
