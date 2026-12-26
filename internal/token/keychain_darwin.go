// Package token keeps the 1Password service account token.
package token

import (
	"errors"
	"os/exec"

	"github.com/keybase/go-keychain"
)

const (
	service = "dev.bwees.agent-secrets"
	account = "service-account-token"
	label   = "agent-secrets service account token"

	exitItemNotFound = 44
)

var errNoToken = errors.New("no token is stored: run `agent-secrets set-token`")

func Load() (string, error) {
	token, err := keychain.GetGenericPassword(service, account, "", "")
	if err != nil {
		return "", err
	}
	if token == nil {
		return "", errNoToken
	}
	return string(token), nil
}

// Save makes a new item each time, because macOS lets only the program that made an
// item read it without a dialog. After an update, this program is not the one that made
// the old item and cannot delete it, but the system tool can.
func Save(token string) error {
	err := exec.Command("/usr/bin/security", "delete-generic-password", "-s", service, "-a", account).Run()
	var exit *exec.ExitError
	if err != nil && !(errors.As(err, &exit) && exit.ExitCode() == exitItemNotFound) {
		return err
	}
	item := keychain.NewGenericPassword(service, account, label, []byte(token), "")
	item.SetSynchronizable(keychain.SynchronizableNo)
	return keychain.AddItem(item)
}
