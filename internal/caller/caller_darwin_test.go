package caller

import (
	"os/exec"
	"testing"
)

func TestTopLevelAncestorIgnoresAppsInTheMiddle(t *testing.T) {
	parents := map[int]int{40: 30, 30: 20, 20: launchdPID}
	got, err := topLevelAncestor(40, func(pid int) (int, error) { return parents[pid], nil })
	if err != nil || got != 20 {
		t.Fatalf("got %d, %v; want 20", got, err)
	}
}

func TestSignatureMatches(t *testing.T) {
	sleep := exec.Command("/bin/sleep", "10")
	if err := sleep.Start(); err != nil {
		t.Fatal(err)
	}
	defer sleep.Process.Kill()

	for requirement, want := range map[string]bool{
		"anchor apple": true,
		App{Identifier: "com.example.app", TeamID: "EXAMPLE123"}.requirement(): false,
		"not a requirement": false,
		"":                  false,
	} {
		if got := signatureMatches(sleep.Process.Pid, requirement); got != want {
			t.Errorf("%q: got %t, want %t", requirement, got, want)
		}
	}
}
