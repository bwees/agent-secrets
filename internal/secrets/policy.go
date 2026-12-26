// Package secrets reads 1Password items and decides which of them callers can have.
package secrets

import (
	"slices"
	"strings"
)

const scheme = "op://"

type Policy struct {
	Vaults     []string `json:"vaults"`
	References []string `json:"references"`
}

func (p Policy) Allows(reference string) bool {
	if slices.Contains(p.References, reference) {
		return true
	}
	path, ok := strings.CutPrefix(reference, scheme)
	if !ok {
		return false
	}
	vault, _, _ := strings.Cut(path, "/")
	return slices.Contains(p.Vaults, vault)
}
