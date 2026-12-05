package activity

import (
	"strings"
	"testing"

	"github.com/ginkohub/linux-discord-presence/internal/config"
)

func build(b *Builder, w Window) *Activity {
	act, _ := b.Build(w)
	return act
}

func testBuilder(t *testing.T, mutate func(*config.Config)) *Builder {
	t.Helper()
	cfg := config.Default()
	if mutate != nil {
		mutate(&cfg)
	}
	b, err := NewBuilder(&cfg)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestBuildBasic(t *testing.T) {
	b := testBuilder(t, nil)
	act := build(b, Window{App: "firefox", Title: "GitHub - Pull requests"})
	if act == nil {
		t.Fatal("expected an activity")
	}
	if act.Details != "Firefox" {
		t.Errorf("details = %q, want Firefox", act.Details)
	}
	if act.State != "GitHub - Pull requests" {
		t.Errorf("state = %q", act.State)
	}
	if act.Timestamps == nil || act.Timestamps.Start == 0 {
		t.Error("expected a start timestamp")
	}
}

func TestBuildDefaultGitHubButton(t *testing.T) {
	b := testBuilder(t, nil)
	act := build(b, Window{App: "firefox", Title: "Docs"})
	if len(act.Buttons) != 1 {
		t.Fatalf("buttons = %+v, want one", act.Buttons)
	}
	btn := act.Buttons[0]
	if btn.Label != "GitHub" {
		t.Errorf("label = %q, want GitHub", btn.Label)
	}
	if btn.URL != "https://github.com/ginkohub/linux-discord-presence" {
		t.Errorf("url = %q", btn.URL)
	}
}

func TestBuildButtonsFiltersAndCaps(t *testing.T) {
	b := testBuilder(t, func(c *config.Config) {
		c.Buttons = []config.Button{
			{Label: "  GitHub  ", URL: " https://github.com/ginkohub/linux-discord-presence "},
			{Label: "", URL: "https://example.com/no-label"},
			{Label: "Bad", URL: "ftp://example.com"},
			{Label: "Second", URL: "https://example.com"},
			{Label: "Third", URL: "https://example.com/third"},
		}
	})
	act := build(b, Window{App: "firefox", Title: "Docs"})
	if len(act.Buttons) != 2 {
		t.Fatalf("buttons = %+v, want two", act.Buttons)
	}
	if act.Buttons[0].Label != "GitHub" || act.Buttons[0].URL != "https://github.com/ginkohub/linux-discord-presence" {
		t.Errorf("first button not cleaned: %+v", act.Buttons[0])
	}
	if act.Buttons[1].Label != "Second" {
		t.Errorf("second button = %+v, want Second", act.Buttons[1])
	}
}

func TestBuildButtonLabelTruncated(t *testing.T) {
	b := testBuilder(t, func(c *config.Config) {
		c.Buttons = []config.Button{{Label: strings.Repeat("x", 40), URL: "https://example.com"}}
	})
	act := build(b, Window{App: "firefox", Title: "Docs"})
	if n := len([]rune(act.Buttons[0].Label)); n != maxButtonLabel {
		t.Errorf("label length = %d, want %d", n, maxButtonLabel)
	}
}

func TestBuildSkipsBlacklisted(t *testing.T) {
	b := testBuilder(t, nil)
	for _, w := range []Window{
		{App: "discord", Title: "Discord"},
		{App: "keepassxc", Title: "Passwords"},
		{App: "bitwarden", Title: "Vault"},
	} {
		act, excluded := b.Build(w)
		if act != nil || !excluded {
			t.Errorf("expected %+v to be excluded, got %+v excluded=%v", w, act, excluded)
		}
	}
}

func TestBuildTitleMentioningBlacklistedWord(t *testing.T) {
	b := testBuilder(t, nil)
	act, excluded := b.Build(Window{App: "ghostty", Title: "Linux Discord rich presence"})
	if excluded || act == nil {
		t.Fatal("a title that mentions discord should still be published")
	}
}

func TestBuildHidesTitle(t *testing.T) {
	b := testBuilder(t, func(c *config.Config) {
		c.HideTitle = []string{`(?i)bank`}
	})
	act := build(b, Window{App: "firefox", Title: "My Bank - Firefox"})
	if act == nil || act.Details != "Firefox" || act.State != "" {
		t.Fatalf("title should be hidden, got %+v", act)
	}
}

func TestBuildTruncatesAndCleans(t *testing.T) {
	b := testBuilder(t, nil)
	act := build(b, Window{App: "code", Title: "line1\n\nline2\t" + strings.Repeat("x", 300)})
	if act == nil {
		t.Fatal("expected an activity")
	}
	if strings.ContainsAny(act.State, "\n\t") {
		t.Errorf("control characters left in %q", act.State)
	}
	if n := len([]rune(act.State)); n > 128 {
		t.Errorf("state not truncated: %d runes", n)
	}
	if !strings.HasPrefix(act.State, "line1 line2 x") {
		t.Errorf("unexpected cleanup: %q", act.State)
	}
}

func TestBuildTitleOnly(t *testing.T) {
	b := testBuilder(t, nil)
	act := build(b, Window{Title: "Desktop"})
	if act == nil || act.Details != "Desktop" || act.State != "" {
		t.Fatalf("expected the title to become details, got %+v", act)
	}
}

func TestBuildNoTitle(t *testing.T) {
	b := testBuilder(t, func(c *config.Config) { c.ShowTitle = false })
	act := build(b, Window{App: "mpv", Title: "some-video.mkv"})
	if act == nil || act.Details != "Mpv" || act.State != "" {
		t.Fatalf("expected only details, got %+v", act)
	}
}

func TestBuildAppNamesAndAssets(t *testing.T) {
	b := testBuilder(t, func(c *config.Config) {
		c.AutoAppIcon = false
		c.AppNames = map[string]string{"com.mitchellh.ghostty": "Ghostty"}
		c.LargeImage = "terminal"
	})
	act := build(b, Window{App: "com.mitchellh.ghostty", Title: "nvim"})
	if act.Details != "Ghostty" {
		t.Errorf("details = %q, want Ghostty", act.Details)
	}
	if act.Assets == nil || act.Assets.LargeImage != "terminal" || act.Assets.LargeText != "Ghostty" {
		t.Errorf("bad assets: %+v", act.Assets)
	}
	if act.Assets.SmallImage == "" {
		t.Error("expected a distro badge icon")
	}
	if act.Assets.SmallText != act.Name {
		t.Errorf("small_text = %q, want the activity name %q", act.Assets.SmallText, act.Name)
	}
}

func TestBuildSmallIconOverride(t *testing.T) {
	b := testBuilder(t, func(c *config.Config) {
		c.SmallImage = "debian"
		c.SmallText = "Debian 13"
	})
	act := build(b, Window{App: "firefox", Title: "Docs"})
	if act.Assets == nil || act.Assets.SmallImage != "debian" || act.Assets.SmallText != "Debian 13" {
		t.Fatalf("bad small assets: %+v", act.Assets)
	}
}

func TestBuildSkipsDuplicateSmallIcon(t *testing.T) {
	b := testBuilder(t, func(c *config.Config) {
		c.AutoAppIcon = false
		c.LargeImage = "same.png"
		c.SmallImage = "same.png"
	})
	act := build(b, Window{App: "firefox", Title: "Docs"})
	if act.Assets == nil || act.Assets.SmallImage != "" {
		t.Fatalf("duplicate badge should be dropped, got %+v", act.Assets)
	}
}

func TestBuildContinuousTimestamp(t *testing.T) {
	b := testBuilder(t, nil)
	first := build(b, Window{App: "firefox", Title: "one"})
	second := build(b, Window{App: "firefox", Title: "two"})
	if first.Timestamps.Start != second.Timestamps.Start {
		t.Error("start timestamp should stay while the app stays focused")
	}
	third := build(b, Window{App: "code", Title: "main.go"})
	if third.Timestamps.Start != first.Timestamps.Start {
		t.Error("start timestamp should not reset when switching windows")
	}
}

func TestDisplayName(t *testing.T) {
	b := testBuilder(t, nil)
	cases := map[string]string{
		"firefox":               "Firefox",
		"google-chrome":         "Google Chrome",
		"org.gnome.Nautilus":    "Nautilus",
		"com.mitchellh.ghostty": "Ghostty",
		"spotify":               "Spotify",
		"":                      "",
	}
	for in, want := range cases {
		if got := b.displayName(in); got != want {
			t.Errorf("displayName(%q) = %q, want %q", in, got, want)
		}
	}
}
