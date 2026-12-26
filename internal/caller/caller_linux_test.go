package caller

import "testing"

func TestSystemUnit(t *testing.T) {
	for cgroup, want := range map[string]string{
		"0::/system.slice/t3.service\n":                                         "t3.service",
		"0::/system.slice/t3.service/child\n":                                   "t3.service",
		"0::/system.slice/docker-1.scope/t3.service\n":                          "docker-1.scope",
		"0::/user.slice/user-1000.slice/user@1000.service/app.slice/t3.service": "",
		"": "",
	} {
		if got := systemUnit(cgroup); got != want {
			t.Errorf("%q: got %q, want %q", cgroup, got, want)
		}
	}
}
