package activity

import "testing"

func TestDetectEnvironment(t *testing.T) {
	name := detectEnvironmentName()
	if name == "" {
		t.Fatal("expected non-empty environment name")
	}
	t.Logf("Detected environment name: %s", name)
}

func TestDistroName(t *testing.T) {
	cases := []struct {
		pretty, name, version, want string
	}{
		{"Debian GNU/Linux 13 (trixie)", "Debian GNU/Linux", "13 (trixie)", "Debian GNU/Linux 13 (trixie)"},
		{"", "Debian GNU/Linux", "13 (trixie)", "Debian GNU/Linux 13 (trixie)"},
		{"", "Arch Linux", "", "Arch Linux"},
		{"", "", "", ""},
	}
	for _, c := range cases {
		if got := distroName(c.pretty, c.name, c.version); got != c.want {
			t.Errorf("distroName(%q, %q, %q) = %q, want %q", c.pretty, c.name, c.version, got, c.want)
		}
	}
}
