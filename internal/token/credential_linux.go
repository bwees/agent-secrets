package token

import (
	"errors"
	"os"
	"path/filepath"
)

const (
	credentialsDirectory = "CREDENTIALS_DIRECTORY"
	credential           = "token"
)

var errManaged = errors.New("systemd gives the token to the service: set services.agent-secrets.tokenFile")

func Load() (string, error) {
	token, err := os.ReadFile(filepath.Join(os.Getenv(credentialsDirectory), credential))
	return string(token), err
}

func Save(string) error { return errManaged }
