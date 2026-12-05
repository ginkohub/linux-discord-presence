package detect

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/ginkohub/linux-discord-presence/internal/activity"
	"github.com/ginkohub/linux-discord-presence/internal/config"
)

// Detector reports the currently focused window.
type Detector interface {
	// Name describes the backend for logs, e.g. "x11 (_NET_ACTIVE_WINDOW)".
	Name() string
	Active() (activity.Window, error)
}

// ErrNoWindow means nothing is focused, for example a locked screen or no open
// window. The presence is cleared without logging it as a failure.
var ErrNoWindow = errors.New("no active window")

func New(cfg *config.Config) (Detector, error) {
	if cfg.WindowCommand != "" {
		return &commandDetector{command: cfg.WindowCommand}, nil
	}

	wayland := os.Getenv("WAYLAND_DISPLAY") != ""
	if wayland {
		if d := waylandDetector(); d != nil {
			return d, nil
		}
		return nil, errors.New("this Wayland compositor has no window-inspection API here; set window_command in the config")
	}
	if os.Getenv("DISPLAY") != "" {
		return newX11Detector()
	}
	return nil, errors.New("no DISPLAY found; run inside a graphical session or set window_command")
}

// waylandDetector picks a compositor-specific backend. Wayland has no portable
// way to read the focused window, so each compositor needs its own tool.
func waylandDetector() Detector {
	desktop := strings.ToLower(os.Getenv("XDG_CURRENT_DESKTOP"))
	switch {
	case os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") != "" || strings.Contains(desktop, "hyprland"):
		if hasExec("hyprctl") {
			return &hyprlandDetector{}
		}
	case os.Getenv("SWAYSOCK") != "" || strings.Contains(desktop, "sway"):
		if hasExec("swaymsg") {
			return &swayDetector{bin: "swaymsg"}
		}
	case strings.Contains(desktop, "i3"):
		if hasExec("i3-msg") {
			return &swayDetector{bin: "i3-msg"}
		}
	case strings.Contains(desktop, "kde") || strings.Contains(desktop, "plasma"):
		if hasExec("kdotool") {
			return &kdotoolDetector{}
		}
	}
	return nil
}

func hasExec(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func runCommand(timeout time.Duration, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && len(exitErr.Stderr) > 0 {
			return nil, fmt.Errorf("%s: %s", name, strings.TrimSpace(string(exitErr.Stderr)))
		}
		return nil, err
	}
	return out, nil
}

// hyprlandDetector uses `hyprctl activewindow -j`.
type hyprlandDetector struct{}

func (d *hyprlandDetector) Name() string { return "hyprland (hyprctl)" }

func (d *hyprlandDetector) Active() (activity.Window, error) {
	out, err := runCommand(2*time.Second, "hyprctl", "activewindow", "-j")
	if err != nil {
		return activity.Window{}, err
	}
	var w struct {
		Class string `json:"class"`
		Title string `json:"title"`
		PID   int    `json:"pid"`
	}
	if err := json.Unmarshal(out, &w); err != nil {
		return activity.Window{}, fmt.Errorf("hyprctl: %w", err)
	}
	if w.Class == "" && w.Title == "" {
		return activity.Window{}, ErrNoWindow
	}
	return activity.Window{App: w.Class, Title: w.Title, PID: w.PID}, nil
}

// swayDetector handles Sway and i3 via their IPC tree.
type swayDetector struct{ bin string }

func (d *swayDetector) Name() string { return "sway/i3 (" + d.bin + ")" }

type swayNode struct {
	Name             string `json:"name"`
	AppID            string `json:"app_id"`
	PID              int    `json:"pid"`
	Focused          bool   `json:"focused"`
	WindowProperties struct {
		Class string `json:"class"`
	} `json:"window_properties"`
	Nodes         []swayNode `json:"nodes"`
	FloatingNodes []swayNode `json:"floating_nodes"`
}

func (d *swayDetector) Active() (activity.Window, error) {
	out, err := runCommand(2*time.Second, d.bin, "-t", "get_tree")
	if err != nil {
		return activity.Window{}, err
	}
	var root swayNode
	if err := json.Unmarshal(out, &root); err != nil {
		return activity.Window{}, fmt.Errorf("%s: %w", d.bin, err)
	}
	if n := findFocused(&root); n != nil {
		app := n.AppID
		if app == "" {
			app = n.WindowProperties.Class
		}
		if app == "" && n.Name == "" {
			return activity.Window{}, ErrNoWindow
		}
		return activity.Window{App: app, Title: n.Name, PID: n.PID}, nil
	}
	return activity.Window{}, ErrNoWindow
}

func findFocused(n *swayNode) *swayNode {
	if n.Focused {
		return n
	}
	for i := range n.Nodes {
		if f := findFocused(&n.Nodes[i]); f != nil {
			return f
		}
	}
	for i := range n.FloatingNodes {
		if f := findFocused(&n.FloatingNodes[i]); f != nil {
			return f
		}
	}
	return nil
}

// kdotoolDetector handles KDE Plasma on Wayland.
type kdotoolDetector struct{}

func (d *kdotoolDetector) Name() string { return "kde (kdotool)" }

func (d *kdotoolDetector) Active() (activity.Window, error) {
	title, err := runCommand(2*time.Second, "kdotool", "getactivewindow", "getwindowname")
	if err != nil {
		return activity.Window{}, err
	}
	class, err := runCommand(2*time.Second, "kdotool", "getactivewindow", "getwindowclassname")
	if err != nil {
		class = nil
	}
	w := activity.Window{App: strings.TrimSpace(string(class)), Title: strings.TrimSpace(string(title))}
	if w.App == "" && w.Title == "" {
		return activity.Window{}, ErrNoWindow
	}
	return w, nil
}

// commandDetector lets users plug in any tool. The command must print a JSON
// object with "app", "title" and optional "pid".
type commandDetector struct{ command string }

func (d *commandDetector) Name() string { return "custom command" }

func (d *commandDetector) Active() (activity.Window, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "sh", "-c", d.command).Output()
	if err != nil {
		return activity.Window{}, err
	}
	var w activity.Window
	if err := json.Unmarshal(out, &w); err != nil {
		return activity.Window{}, fmt.Errorf("window_command output is not JSON: %w", err)
	}
	if w.App == "" && w.Title == "" {
		return activity.Window{}, ErrNoWindow
	}
	return w, nil
}
