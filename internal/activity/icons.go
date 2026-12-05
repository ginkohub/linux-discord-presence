package activity

import (
	"net/url"
	"strconv"
	"strings"
)

// knownAppIcons maps common Linux app classes and names to dashboard icon slugs.
var knownAppIcons = map[string]string{
	"firefox":               "firefox",
	"google-chrome":         "google-chrome",
	"chrome":                "google-chrome",
	"chromium":              "chromium",
	"brave":                 "brave",
	"brave-browser":         "brave",
	"opera":                 "opera",
	"code":                  "visual-studio-code",
	"vscode":                "visual-studio-code",
	"visual-studio-code":    "visual-studio-code",
	"spotify":               "spotify",
	"steam":                 "steam",
	"telegram":              "telegram",
	"telegram-desktop":      "telegram",
	"slack":                 "slack",
	"obsidian":              "obsidian",
	"gimp":                  "gimp",
	"blender":               "blender",
	"ghostty":               "ghostty",
	"com.mitchellh.ghostty": "ghostty",
	"neovim":                "neovim",
	"nvim":                  "neovim",
	"git":                   "git",
	"github":                "github",
	"alacritty":             "terminal",
	"foot":                  "terminal",
	"wezterm":               "terminal",
	"kitty":                 "terminal",
	"gnome-terminal":        "terminal",
	"konsole":               "terminal",
	"xterm":                 "terminal",
	"terminator":            "terminal",
	"nautilus":              "files",
	"org.gnome.nautilus":    "files",
	"thunar":                "files",
	"dolphin":               "files",
	"gedit":                 "gedit",
	"org.gnome.gedit":       "gedit",
}

const cdnIconBase = "https://cdn.jsdelivr.net/gh/homarr-labs/dashboard-icons/png/"

// knownDistroIcons maps the ID field of /etc/os-release to a dashboard-icons slug.
var knownDistroIcons = map[string]string{
	"debian":              "debian-linux",
	"arch":                "arch-linux",
	"archarm":             "arch-linux",
	"manjaro":             "manjaro-linux",
	"endeavouros":         "endeavouros-linux",
	"cachyos":             "cachyos-linux",
	"garuda":              "garuda-linux",
	"omarchy":             "omarchy",
	"ubuntu":              "ubuntu-linux",
	"kubuntu":             "kubuntu-linux",
	"lubuntu":             "lubuntu-linux",
	"xubuntu":             "xubuntu-linux",
	"linuxmint":           "linux-mint",
	"mint":                "linux-mint",
	"zorin":               "zorin-linux",
	"fedora":              "fedora",
	"rhel":                "redhat-linux",
	"redhat":              "redhat-linux",
	"centos":              "centos",
	"rocky":               "rocky-linux",
	"almalinux":           "alma-linux",
	"alma":                "alma-linux",
	"nixos":               "nixos",
	"opensuse":            "opensuse",
	"opensuse-leap":       "opensuse",
	"opensuse-tumbleweed": "opensuse",
	"suse":                "opensuse",
	"sles":                "opensuse",
	"gentoo":              "gentoo-linux",
	"funtoo":              "gentoo-linux",
	"alpine":              "alpine-linux",
	"void":                "void-linux",
	"solus":               "solus",
	"chimera":             "chimera-linux",
	"kali":                "kali-linux",
	"raspbian":            "raspberry-pi",
	"raspberrypi":         "raspberry-pi",
	"raspberry-pi":        "raspberry-pi",
}

// badgeSize is the pixel canvas of the distro badge.
const badgeSize = 256

// badgeInset is the largest size the artwork may take inside badgeSize. It is
// kept under 70.7% so the whole square fits in Discord's circular mask.
const badgeInset = 176

// resolveDistroIcon returns a badge URL for the current distro.
func resolveDistroIcon() string {
	return distroIconURL(detectDistroID())
}

// distroIconURL falls back to the Tux logo for unknown distros.
func distroIconURL(id string) string {
	slug, ok := knownDistroIcons[strings.ToLower(strings.TrimSpace(id))]
	if !ok {
		slug = "tux"
	}
	return paddedIconURL(cdnIconBase + slug + ".png")
}

// paddedIconURL puts the artwork on a transparent square canvas. Discord shows
// the small asset in a circle, so a full-bleed logo loses its edges. The inner
// request shrinks the icon; the outer one pads it without scaling it again.
func paddedIconURL(src string) string {
	inner := "images.weserv.nl/?url=" + strings.TrimPrefix(src, "https://") +
		"&w=" + strconv.Itoa(badgeInset) + "&h=" + strconv.Itoa(badgeInset) +
		"&fit=contain&output=png"
	return "https://wsrv.nl/?url=" + url.QueryEscape(inner) +
		"&w=" + strconv.Itoa(badgeSize) + "&h=" + strconv.Itoa(badgeSize) +
		"&fit=contain&we&cbg=transparent&output=png"
}

// resolveAppIcon returns an icon URL or asset key for the given app class/name.
func resolveAppIcon(class, appDisplayName string, customIcons map[string]string, auto bool) string {
	lowerClass := strings.ToLower(strings.TrimSpace(class))
	lowerDisplay := strings.ToLower(strings.TrimSpace(appDisplayName))

	// The user's own mapping wins over the built-in table.
	if customIcons != nil {
		if icon, ok := customIcons[class]; ok && icon != "" {
			return icon
		}
		if icon, ok := customIcons[lowerClass]; ok && icon != "" {
			return icon
		}
		if icon, ok := customIcons[lowerDisplay]; ok && icon != "" {
			return icon
		}
		if i := strings.LastIndexAny(lowerClass, "./"); i >= 0 && i+1 < len(lowerClass) {
			if icon, ok := customIcons[lowerClass[i+1:]]; ok && icon != "" {
				return icon
			}
		}
	}

	if !auto {
		return ""
	}

	if slug, ok := knownAppIcons[lowerClass]; ok {
		return cdnIconBase + slug + ".png"
	}
	if slug, ok := knownAppIcons[lowerDisplay]; ok {
		return cdnIconBase + slug + ".png"
	}
	if i := strings.LastIndexAny(lowerClass, "./"); i >= 0 && i+1 < len(lowerClass) {
		base := lowerClass[i+1:]
		if slug, ok := knownAppIcons[base]; ok {
			return cdnIconBase + slug + ".png"
		}
	}

	return ""
}
