package activity

import (
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/ginkohub/linux-discord-presence/internal/config"
)

// Window is the currently focused window, normalized across desktop backends.
type Window struct {
	App   string // WM_CLASS instance/app_id, e.g. "firefox"
	Title string
	PID   int
}

// Activity is the subset of Discord's rich presence payload used here.
type Activity struct {
	Name       string          `json:"name,omitempty"`
	Details    string          `json:"details,omitempty"`
	State      string          `json:"state,omitempty"`
	Timestamps *timestamps     `json:"timestamps,omitempty"`
	Assets     *assets         `json:"assets,omitempty"`
	Buttons    []config.Button `json:"buttons,omitempty"`
}

type timestamps struct {
	Start int64 `json:"start"`
}

type assets struct {
	LargeImage string `json:"large_image,omitempty"`
	LargeText  string `json:"large_text,omitempty"`
	SmallImage string `json:"small_image,omitempty"`
	SmallText  string `json:"small_text,omitempty"`
}

type Builder struct {
	cfg       *config.Config
	blacklist []*regexp.Regexp
	hideTitle []*regexp.Regexp

	app       string
	startedAt time.Time
}

func NewBuilder(cfg *config.Config) (*Builder, error) {
	blacklist, err := config.CompilePatterns(cfg.Blacklist, "blacklist")
	if err != nil {
		return nil, err
	}
	hideTitle, err := config.CompilePatterns(cfg.HideTitle, "hide_title")
	if err != nil {
		return nil, err
	}
	return &Builder{cfg: cfg, blacklist: blacklist, hideTitle: hideTitle}, nil
}

// Build turns a window into an activity. The second result reports that the
// blacklist excluded the window, and the caller should keep the previous app
// on the profile. A nil activity without that flag means there is nothing to
// show, such as a locked screen or a focused desktop.
func (b *Builder) Build(w Window) (*Activity, bool) {
	app := b.displayName(w.App)
	title := cleanText(w.Title)

	haystack := app + " " + title
	for _, re := range b.blacklist {
		if re.MatchString(haystack) {
			return nil, true
		}
	}
	if app == "" && title == "" {
		return nil, false
	}

	act := &Activity{
		Name:    b.activityName(),
		Details: truncate(app, 128),
	}
	if title != "" && b.cfg.ShowTitle && !matchesAny(b.hideTitle, haystack) {
		act.State = truncate(title, 128)
	}
	if act.Details == "" {
		act.Details = act.State
		act.State = ""
	}

	if b.cfg.StartTimestamp {
		if b.startedAt.IsZero() {
			b.startedAt = time.Now()
		}
		act.Timestamps = &timestamps{Start: b.startedAt.UnixMilli()}
	}

	distroIcon := resolveDistroIcon()
	icon := resolveAppIcon(w.App, app, b.cfg.AppIcons, b.cfg.AutoAppIcon)
	if icon == "" {
		icon = b.cfg.LargeImage
	}
	if icon == "" {
		icon = distroIcon
	}

	largeText := b.cfg.LargeText
	if largeText == "" {
		largeText = app
	}

	smallImage := b.cfg.SmallImage
	if smallImage == "" {
		smallImage = distroIcon
	}
	smallText := b.cfg.SmallText
	if smallText == "" {
		smallText = act.Name
	}

	if icon != "" {
		act.Assets = &assets{
			LargeImage: icon,
			LargeText:  truncate(cleanText(largeText), 128),
		}
		// Skip the badge when it would repeat the large icon.
		if smallImage != "" && smallImage != icon {
			act.Assets.SmallImage = smallImage
			act.Assets.SmallText = truncate(cleanText(smallText), 128)
		}
	}
	act.Buttons = resolveButtons(b.cfg.Buttons)
	return act, false
}

// Discord shows at most two buttons and limits their label and URL length.
const (
	maxButtons     = 2
	maxButtonLabel = 32
	maxButtonURL   = 512
)

func resolveButtons(in []config.Button) []config.Button {
	var out []config.Button
	for _, btn := range in {
		label := truncate(cleanText(btn.Label), maxButtonLabel)
		raw := strings.TrimSpace(btn.URL)
		if label == "" || !validButtonURL(raw) {
			continue
		}
		out = append(out, config.Button{Label: label, URL: raw})
		if len(out) == maxButtons {
			break
		}
	}
	return out
}

func validButtonURL(raw string) bool {
	if len(raw) > maxButtonURL {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func (b *Builder) activityName() string {
	if b.cfg.ActivityName != "" {
		return b.cfg.ActivityName
	}
	return detectEnvironmentName()
}

func (b *Builder) displayName(class string) string {
	if name, ok := b.cfg.AppNames[class]; ok {
		return name
	}
	if i := strings.LastIndexAny(class, "./"); i >= 0 && i+1 < len(class) {
		if base := class[i+1:]; base != "" {
			class = base
		}
	}
	if name, ok := b.cfg.AppNames[class]; ok {
		return name
	}
	return titleCaseWords(class)
}

func titleCaseWords(s string) string {
	s = strings.NewReplacer("-", " ", "_", " ", ".", " ").Replace(s)
	fields := strings.Fields(s)
	for i, f := range fields {
		if f != strings.ToLower(f) {
			continue
		}
		r := []rune(f)
		r[0] = unicode.ToUpper(r[0])
		fields[i] = string(r)
	}
	return strings.Join(fields, " ")
}

func matchesAny(res []*regexp.Regexp, s string) bool {
	for _, re := range res {
		if re.MatchString(s) {
			return true
		}
	}
	return false
}

// cleanText strips control characters, collapses whitespace and trims ends.
func cleanText(s string) string {
	var sb strings.Builder
	space := false
	for _, r := range s {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			space = true
			continue
		}
		if space && sb.Len() > 0 {
			sb.WriteRune(' ')
		}
		space = false
		sb.WriteRune(r)
	}
	return strings.TrimSpace(sb.String())
}

func truncate(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return strings.TrimSpace(string(r[:max]))
}

// Line formats an activity for the tray menu.
func Line(act *Activity) string {
	if act == nil {
		return ""
	}
	line := act.Details
	if act.State != "" {
		line += " | " + act.State
	}
	return strings.TrimSpace(line)
}
