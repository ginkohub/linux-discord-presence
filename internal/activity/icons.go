package activity

import (
	"net/url"
	"strconv"
	"strings"
)

// knownAppIcons maps common Linux app classes and names to a dashboard icon
// slug or a full icon URL. Keys are lowercase.
var knownAppIcons = map[string]string{
	"1password":                 "1password",
	"alacritty":                 "alacritty",
	"apple-music":               "apple-music",
	"armcord":                   "discord",
	"audacious":                 "music",
	"audacity":                  "audacity",
	"betterbird":                "thunderbird",
	"bitwarden":                 "bitwarden",
	"blender":                   "blender",
	"brave":                     "brave",
	"brave-browser":             "brave",
	"caja":                      "files",
	"celluloid":                 "video",
	"chrome":                    "google-chrome",
	"chromium":                  "chromium",
	"chromium-browser":          "chromium",
	"clementine":                "music",
	"code":                      "visual-studio-code",
	"code-insiders":             "visual-studio-code",
	"code-oss":                  "visual-studio-code",
	"codium":                    "https://cdn.jsdelivr.net/gh/selfhst/icons/png/vscodium.png",
	"com.mitchellh.ghostty":     "ghostty",
	"davinci-resolve":           "video",
	"deluge":                    "deluge",
	"discord":                   "discord",
	"discord-canary":            "discord",
	"discord-ptb":               "discord",
	"docker":                    "docker",
	"dolphin":                   "dolphin",
	"dropbox":                   "dropbox",
	"eclipse":                   "eclipse",
	"edge":                      "edge",
	"element":                   "element",
	"element-desktop":           "element",
	"elisa":                     "music",
	"emacs":                     "emacs",
	"epic-games":                "epic-games",
	"equibop":                   "discord",
	"evernote":                  "evernote",
	"evince":                    "pdf",
	"firefox":                   "firefox",
	"firefox-developer-edition": "firefox-developer-edition",
	"firefox-esr":               "firefox",
	"firefox-nightly":           "firefox-nightly",
	"foot":                      "terminal",
	"freeoffice":                "softmakerfreeoffice",
	"geany":                     "text-document",
	"gedit":                     "text-document",
	"ghostty":                   "ghostty",
	"gimp":                      "gimp",
	"git":                       "git",
	"github":                    "github",
	"gitlab":                    "gitlab",
	"gnome-terminal":            "terminal",
	"gnome-terminal-server":     "terminal",
	"gnome-text-editor":         "text-document",
	"google-chrome":             "google-chrome",
	"google-chrome-stable":      "google-chrome",
	"gvim":                      "vim",
	"handbrake":                 "handbrake",
	"helix":                     "helix",
	"hx":                        "helix",
	"inkscape":                  "https://cdn.jsdelivr.net/gh/selfhst/icons/png/inkscape.png",
	"jetbrains-toolbox":         "jetbrains-toolbox",
	"joplin":                    "joplin",
	"kate":                      "text-document",
	"kdenlive":                  "video",
	"keepassxc":                 "keepassxc",
	"kitty":                     "terminal",
	"kodi":                      "kodi",
	"konsole":                   "terminal",
	"kwrite":                    "text-document",
	"leafpad":                   "text-document",
	"legcord":                   "discord",
	"libreoffice":               "libreoffice",
	"libreoffice-base":          "libreoffice-colibre-database",
	"libreoffice-calc":          "libreoffice-colibre-spreadsheet",
	"libreoffice-draw":          "libreoffice-colibre-graphic",
	"libreoffice-impress":       "libreoffice-colibre-presentation",
	"libreoffice-writer":        "libreoffice-colibre-text",
	"librewolf":                 "librewolf",
	"logseq":                    "logseq",
	"mega":                      "mega-nz",
	"megasync":                  "mega-nz",
	"micro":                     "micro",
	"microsoft-edge":            "edge",
	"microsoft-excel":           "microsoft-excel",
	"microsoft-onenote":         "microsoft-onenote",
	"microsoft-outlook":         "microsoft-outlook",
	"microsoft-powerpoint":      "microsoft-powerpoint",
	"microsoft-remote-desktop":  "microsoft-remote-desktop",
	"microsoft-teams":           "microsoft-teams",
	"microsoft-teams-for-linux": "microsoft-teams",
	"microsoft-word":            "microsoft-word",
	"minecraft":                 "minecraft",
	"mousepad":                  "text-document",
	"mpv":                       "video",
	"mullvad-browser":           "mullvad-browser",
	"mupdf":                     "pdf",
	"nautilus":                  "files",
	"nemo":                      "files",
	"neovim":                    "neovim",
	"nextcloud":                 "nextcloud",
	"notesnook":                 "notesnook",
	"notion":                    "notion",
	"nvim":                      "neovim",
	"obs":                       "video",
	"obs-studio":                "video",
	"obsidian":                  "obsidian",
	"okular":                    "pdf",
	"onlyoffice":                "onlyoffice",
	"onlyoffice-desktopeditors": "onlyoffice",
	"opera":                     "opera",
	"org.gnome.evince":          "pdf",
	"org.gnome.gedit":           "text-document",
	"org.gnome.nautilus":        "files",
	"org.gnome.texteditor":      "text-document",
	"org.kde.okular":            "pdf",
	"org.telegram.desktop":      "telegram",
	"pcmanfm":                   "files",
	"pcmanfm-qt":                "files",
	"pluma":                     "text-document",
	"podman":                    "podman",
	"postman":                   "postman",
	"qbittorrent":               "qbittorrent",
	"qutebrowser":               "https://cdn.jsdelivr.net/gh/homarr-labs/dashboard-icons@main/png/qutebrowser.png",
	"remmina":                   "remmina",
	"remnote":                   "remnote",
	"rhythmbox":                 "music",
	"rutorrent":                 "rutorrent",
	"shotcut":                   "video",
	"signal":                    "signal",
	"signal-desktop":            "signal",
	"skype":                     "skype",
	"skypeforlinux":             "skype",
	"slack":                     "slack",
	"soffice":                   "libreoffice",
	"softmaker-freeoffice":      "softmakerfreeoffice",
	"spotify":                   "spotify",
	"sqlitebrowser":             "sqlitebrowser",
	"st":                        "terminal",
	"standard-notes":            "standard-notes",
	"steam":                     "steam",
	"strawberry":                "music",
	"syncthing":                 "syncthing",
	"teams":                     "microsoft-teams",
	"telegram":                  "telegram",
	"telegram-desktop":          "telegram",
	"terminator":                "terminal",
	"thunar":                    "files",
	"thunderbird":               "thunderbird",
	"tilix":                     "terminal",
	"tor-browser":               "https://cdn.jsdelivr.net/gh/selfhst/icons/png/tor-browser.png",
	"torbrowser":                "https://cdn.jsdelivr.net/gh/selfhst/icons/png/tor-browser.png",
	"totem":                     "video",
	"transmission":              "transmission",
	"urxvt":                     "terminal",
	"veracrypt":                 "vera-crypt",
	"vesktop":                   "discord",
	"vim":                       "vim",
	"virtualbox":                "virtualbox",
	"visual-studio-code":        "visual-studio-code",
	"vivaldi":                   "vivaldi",
	"vivaldi-stable":            "vivaldi",
	"vlc":                       "video",
	"vrchat":                    "vrchat",
	"vscode":                    "visual-studio-code",
	"vscodium":                  "https://cdn.jsdelivr.net/gh/selfhst/icons/png/vscodium.png",
	"webcord":                   "discord",
	"webtorrent":                "webtorrent",
	"wezterm":                   "terminal",
	"whatsapp":                  "whatsapp",
	"whatsapp-for-linux":        "whatsapp",
	"xed":                       "text-document",
	"xfce4-terminal":            "terminal",
	"xpdf":                      "pdf",
	"xterm":                     "terminal",
	"youtube-music":             "youtube-music",
	"zathura":                   "pdf",
	"zed":                       "https://cdn.jsdelivr.net/gh/selfhst/icons/png/zed.png",
	"zen":                       "zen-browser",
	"zen-browser":               "zen-browser",
	"zoom":                      "zoom",
	"zoom.us":                   "zoom",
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
		return appIconURL(slug)
	}
	if slug, ok := knownAppIcons[lowerDisplay]; ok {
		return appIconURL(slug)
	}
	if i := strings.LastIndexAny(lowerClass, "./"); i >= 0 && i+1 < len(lowerClass) {
		base := lowerClass[i+1:]
		if slug, ok := knownAppIcons[base]; ok {
			return appIconURL(slug)
		}
	}

	return ""
}

// appIconURL turns a table value into an asset URL. Values already written as
// a full URL are returned unchanged; everything else is a dashboard icon slug.
func appIconURL(value string) string {
	if strings.HasPrefix(value, "http://") || strings.HasPrefix(value, "https://") {
		return value
	}
	return cdnIconBase + value + ".png"
}
