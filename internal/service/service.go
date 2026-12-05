// Package service installs and removes the systemd user unit that autostarts
// the daemon.
package service

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ginkohub/linux-discord-presence/internal/config"
)

const UnitName = config.AppName + ".service"

// BinaryPath returns where --install copies the executable.
func BinaryPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		home = os.Getenv("HOME")
	}
	if home == "" {
		return "", errors.New("cannot find home directory")
	}
	return filepath.Join(home, ".local", "bin", config.AppName), nil
}

// UnitPath returns the per-user systemd unit location.
func UnitPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		dir = filepath.Join(os.Getenv("HOME"), ".config")
	}
	return filepath.Join(dir, "systemd", "user", UnitName), nil
}

// Unit renders the unit for a binary and config path. Relative config paths
// are made absolute so systemd resolves them the same way every time.
func Unit(execPath, configPath string) string {
	if abs, err := filepath.Abs(configPath); err == nil {
		configPath = abs
	}
	args := []string{quoteArg(execPath), "--config", quoteArg(configPath)}
	return fmt.Sprintf(`[Unit]
Description=Discord Rich Presence for the focused Linux window
After=graphical-session.target

[Service]
ExecStart=%s
Restart=on-failure
RestartSec=5

[Install]
WantedBy=default.target
`, strings.Join(args, " "))
}

// Install copies the executable to ~/.local/bin, writes the unit and enables
// it for the current user.
func Install(execPath, configPath string) error {
	binPath, err := BinaryPath()
	if err != nil {
		return err
	}
	if err := copyExecutable(execPath, binPath); err != nil {
		return err
	}
	path, err := UnitPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create systemd user directory: %w", err)
	}
	if err := os.WriteFile(path, []byte(Unit(binPath, configPath)), 0o644); err != nil {
		return fmt.Errorf("write unit: %w", err)
	}
	if err := systemctl("daemon-reload"); err != nil {
		return err
	}
	// The user manager may not have the graphical session variables. This is
	// best effort: the service still starts without them, but window
	// detection on X11 and Wayland needs them.
	_ = systemctl("import-environment", "DISPLAY", "WAYLAND_DISPLAY", "XDG_RUNTIME_DIR", "XDG_CURRENT_DESKTOP")
	if err := systemctl("enable", "--now", UnitName); err != nil {
		return err
	}
	return nil
}

// Uninstall stops the unit and deletes it and the installed binary.
func Uninstall() error {
	path, err := UnitPath()
	if err != nil {
		return err
	}
	_ = systemctl("disable", "--now", UnitName)
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove unit: %w", err)
	}
	if binPath, err := BinaryPath(); err == nil {
		if err := os.Remove(binPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove binary: %w", err)
		}
	}
	return systemctl("daemon-reload")
}

// copyExecutable replaces dst with src. It writes a temporary file and renames
// it so a failed copy never leaves a partial binary in place. Reinstalling from
// the installed path is a no-op.
func copyExecutable(src, dst string) error {
	srcInfo, err := os.Stat(src)
	if err != nil {
		return fmt.Errorf("stat %s: %w", src, err)
	}
	if dstInfo, err := os.Stat(dst); err == nil && os.SameFile(srcInfo, dstInfo) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return fmt.Errorf("create binary directory: %w", err)
	}
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("open %s: %w", src, err)
	}
	defer in.Close()

	out, err := os.CreateTemp(filepath.Dir(dst), "."+config.AppName+"-*")
	if err != nil {
		return fmt.Errorf("create temporary binary: %w", err)
	}
	tmp := out.Name()
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(tmp)
		return fmt.Errorf("copy binary: %w", err)
	}
	if err := out.Chmod(0o755); err != nil {
		out.Close()
		os.Remove(tmp)
		return fmt.Errorf("chmod binary: %w", err)
	}
	if err := out.Close(); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("close binary: %w", err)
	}
	if err := os.Rename(tmp, dst); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("install binary: %w", err)
	}
	return nil
}

func systemctl(args ...string) error {
	cmd := exec.Command("systemctl", append([]string{"--user"}, args...)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return fmt.Errorf("systemctl %s: %s", strings.Join(args, " "), msg)
		}
		return fmt.Errorf("systemctl %s: %w", strings.Join(args, " "), err)
	}
	return nil
}

func quoteArg(s string) string {
	if strings.ContainsAny(s, " \t\"'\\") {
		return strconv.Quote(s)
	}
	return s
}
