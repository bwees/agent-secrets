package secrets

import "testing"

func TestPolicyAllows(t *testing.T) {
	policy := Policy{
		Vaults:     []string{"Agents"},
		References: []string{"op://Developer/Token/credential"},
	}
	for reference, want := range map[string]bool{
		"op://Agents/item/field":             true,
		"op://Developer/Token/credential":    true,
		"op://Developer/SSH Key/private key": false,
		"op://Developer/Token/credential/..": false,
		"op://AgentsPrivate/item/field":      false,
		"Agents/item/field":                  false,
		"":                                   false,
	} {
		if got := policy.Allows(reference); got != want {
			t.Errorf("%q: got %t, want %t", reference, got, want)
		}
	}
}
