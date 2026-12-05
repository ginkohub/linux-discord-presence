package activity

import (
	"strings"
	"testing"
)

func TestResolveAppIcon(t *testing.T) {
	custom := map[string]string{
		"firefox": "https://custom.site/my-fox.png",
		"ghostty": "terminal-custom",
	}

	if icon := resolveAppIcon("firefox", "Firefox", custom, true); icon != "https://custom.site/my-fox.png" {
		t.Errorf("expected custom firefox icon, got %s", icon)
	}

	if icon := resolveAppIcon("firefox", "Firefox", nil, true); !strings.Contains(icon, "firefox.png") {
		t.Errorf("expected cdn firefox icon, got %s", icon)
	}

	if icon := resolveAppIcon("com.mitchellh.ghostty", "Ghostty", nil, true); !strings.Contains(icon, "ghostty.png") {
		t.Errorf("expected ghostty icon, got %s", icon)
	}

	if icon := resolveAppIcon("code", "Code", nil, true); !strings.Contains(icon, "visual-studio-code.png") {
		t.Errorf("expected vs code icon, got %s", icon)
	}

	if icon := resolveAppIcon("firefox", "Firefox", nil, false); icon != "" {
		t.Errorf("expected empty icon when auto=false, got %s", icon)
	}
}

func TestDistroIconURL(t *testing.T) {
	cases := map[string]string{
		"debian":              "debian-linux",
		"arch":                "arch-linux",
		"manjaro":             "manjaro-linux",
		"ubuntu":              "ubuntu-linux",
		"linuxmint":           "linux-mint",
		"fedora":              "fedora",
		"nixos":               "nixos",
		"opensuse-tumbleweed": "opensuse",
		"gentoo":              "gentoo-linux",
		"alpine":              "alpine-linux",
		"kali":                "kali-linux",
		"raspbian":            "raspberry-pi",
		"rocky":               "rocky-linux",
		"archarm":             "arch-linux",
		"pop":                 "tux",
		"":                    "tux",
	}
	for id, want := range cases {
		got := distroIconURL(id)
		if !strings.Contains(got, want+".png") {
			t.Errorf("distroIconURL(%q) = %q, want the %s.png icon", id, got, want)
		}
		if !strings.HasPrefix(got, "https://wsrv.nl/?url=") {
			t.Errorf("distroIconURL(%q) = %q, want a padded wsrv.nl URL", id, got)
		}
		if !strings.Contains(got, "fit=contain&we&cbg=transparent") {
			t.Errorf("distroIconURL(%q) = %q, want the transparent padding request", id, got)
		}
		// Discord rejects asset strings longer than 300 characters.
		if len(got) > 300 {
			t.Errorf("distroIconURL(%q) is %d chars, over Discord's 300 limit", id, len(got))
		}
	}
}

func TestPaddedIconURLKeepsSource(t *testing.T) {
	src := cdnIconBase + "debian-linux.png"
	got := paddedIconURL(src)
	if !strings.Contains(got, "debian-linux.png") {
		t.Errorf("padded URL lost the source: %q", got)
	}
	// A square of side s fits inside a circle of diameter d only when
	// s <= d/sqrt(2) (~0.707d). Keep a small safety margin at 0.7.
	if badgeInset*10 > badgeSize*7 {
		t.Errorf("badgeInset %d does not fit inside badgeSize %d", badgeInset, badgeSize)
	}
}

func TestDistroIconTableHasNoEmptySlugs(t *testing.T) {
	for id, slug := range knownDistroIcons {
		if slug == "" {
			t.Errorf("distro %q maps to an empty slug", id)
		}
	}
}
