package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

const AppName = "linux-discord-presence"

// DefaultClientID is the shared Discord application used when the config does
// not name one. Users can replace it with their own application ID.
const DefaultClientID = "1575694664172830790"

// Button is a link shown under the Discord activity.
type Button struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// Config is the on-disk configuration, at
// ~/.config/linux-discord-presence/config.json by default.
type Config struct {
	// ClientID is the application ID from https://discord.com/developers/applications.
	ClientID string `json:"client_id"`

	// PollSeconds controls how often the active window is checked.
	PollSeconds int `json:"poll_seconds"`

	// ShowTitle puts the window title in the "state" line.
	ShowTitle bool `json:"show_title"`

	// StartTimestamp shows "for 00:12" based on when the app was focused.
	StartTimestamp bool `json:"start_timestamp"`

	// Blacklist holds regexes. Matching windows are ignored, so the last shown
	// app stays on the profile.
	Blacklist []string `json:"blacklist"`

	// HideTitle holds regexes. Matching windows show only the app name.
	HideTitle []string `json:"hide_title"`

	// AppNames overrides the display name for a WM_CLASS / app_id, e.g.
	// {"com.mitchellh.ghostty": "Ghostty"}.
	AppNames map[string]string `json:"app_names"`

	// AppIcons maps app classes/slugs to specific image URLs or Discord asset keys.
	// Example: {"firefox": "https://example.com/firefox.png"}
	AppIcons map[string]string `json:"app_icons"`

	// AutoAppIcon resolves icons for known applications from a public icon CDN.
	AutoAppIcon bool `json:"auto_app_icon"`

	// LargeImage is a fallback asset key or URL used when no app-specific icon is found.
	LargeImage string `json:"large_image"`
	// LargeText is the hover text for LargeImage.
	LargeText string `json:"large_text"`

	// SmallImage is the badge icon. When empty it defaults to the distro icon.
	SmallImage string `json:"small_image"`
	// SmallText is the hover text for SmallImage. When empty it defaults to the
	// environment name.
	SmallText string `json:"small_text"`

	// Buttons are up to two links shown under the activity.
	Buttons []Button `json:"buttons"`

	// WindowCommand overrides window detection. It is run through `sh -c` and
	// must print {"app": "...", "title": "...", "pid": 123} to stdout.
	WindowCommand string `json:"window_command"`

	// ActivityName overrides the game title ("Playing <ActivityName>").
	// When empty, it defaults to the PRETTY_NAME from /etc/os-release, e.g.
	// "Debian GNU/Linux 13 (trixie)".
	ActivityName string `json:"activity_name"`
}

func Default() Config {
	return Config{
		ClientID:       DefaultClientID,
		PollSeconds:    2,
		ShowTitle:      true,
		StartTimestamp: true,
		AutoAppIcon:    true,
		Blacklist: []string{
			// Anchored to the app class so a window title that mentions these
			// words is still published.
			`(?i)^discord( |$)`,
			`(?i)^keepass`,
			`(?i)^bitwarden`,
			`(?i)^1password`,
			`(?i)^enpass`,
			`(?i)^password`,
		},
		HideTitle: []string{},
		AppNames:  map[string]string{},
		AppIcons:  map[string]string{},
		Buttons: []Button{
			{Label: "GitHub", URL: "https://github.com/ginkohub/linux-discord-presence"},
		},
	}
}

func DefaultPath() string {
	if p := os.Getenv("PRESENCE_CONFIG"); p != "" {
		return p
	}
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		dir = filepath.Join(os.Getenv("HOME"), ".config")
	}
	return filepath.Join(dir, AppName, "config.json")
}

// Load reads path, writing a template first if it does not exist.
// created reports whether the file was just generated.
func Load(path string) (cfg *Config, created bool, err error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		defaults := Default()
		if werr := Write(path, &defaults); werr != nil {
			return nil, false, werr
		}
		return &defaults, true, nil
	}
	if err != nil {
		return nil, false, err
	}

	defaults := Default()
	cfg = &defaults
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, false, fmt.Errorf("parse %s: %w", path, err)
	}
	if env := os.Getenv("DISCORD_CLIENT_ID"); env != "" {
		cfg.ClientID = env
	}
	if cfg.PollSeconds < 1 {
		cfg.PollSeconds = 2
	}
	if cfg.AppNames == nil {
		cfg.AppNames = map[string]string{}
	}
	if cfg.AppIcons == nil {
		cfg.AppIcons = map[string]string{}
	}
	return cfg, false, nil
}

func Write(path string, cfg *Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func (c *Config) PollInterval() time.Duration {
	return time.Duration(c.PollSeconds) * time.Second
}

func CompilePatterns(patternList []string, field string) ([]*regexp.Regexp, error) {
	out := make([]*regexp.Regexp, 0, len(patternList))
	for _, p := range patternList {
		re, err := regexp.Compile(p)
		if err != nil {
			return nil, fmt.Errorf("%s: invalid regex %q: %w", field, p, err)
		}
		out = append(out, re)
	}
	return out, nil
}

// ValidClientID reports whether id is a Discord application ID.
func ValidClientID(id string) bool {
	if len(id) < 17 || len(id) > 20 {
		return false
	}
	for _, r := range id {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
