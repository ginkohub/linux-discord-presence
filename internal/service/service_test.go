package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUnitWritesExecStartAndConfig(t *testing.T) {
	got := Unit("/usr/local/bin/linux-discord-presence", "/home/user/.config/linux-discord-presence/config.json")

	for _, want := range []string{
		"ExecStart=/usr/local/bin/linux-discord-presence --config /home/user/.config/linux-discord-presence/config.json",
		"Restart=on-failure",
		"WantedBy=default.target",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("unit does not contain %q:\n%s", want, got)
		}
	}
}

func TestUnitQuotesPathsWithSpaces(t *testing.T) {
	got := Unit("/home/user/My Apps/linux-discord-presence", "/home/user/My Config/config.json")
	if !strings.Contains(got, `ExecStart="/home/user/My Apps/linux-discord-presence" --config "/home/user/My Config/config.json"`) {
		t.Errorf("paths with spaces are not quoted:\n%s", got)
	}
}

func TestUnitPath(t *testing.T) {
	path, err := UnitPath()
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != UnitName {
		t.Errorf("UnitPath() = %q, want base %q", path, UnitName)
	}
	if !strings.Contains(path, filepath.Join("systemd", "user")) {
		t.Errorf("UnitPath() = %q, want a systemd user path", path)
	}
}

func TestBinaryPath(t *testing.T) {
	t.Setenv("HOME", "/home/user")
	path, err := BinaryPath()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join("/home/user", ".local", "bin", "linux-discord-presence")
	if path != want {
		t.Errorf("BinaryPath() = %q, want %q", path, want)
	}
}

func TestCopyExecutable(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	if err := os.WriteFile(src, []byte("binary"), 0o600); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(dir, "nested", "dst")
	if err := copyExecutable(src, dst); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "binary" {
		t.Errorf("copied content = %q, want %q", data, "binary")
	}
	info, err := os.Stat(dst)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o755 {
		t.Errorf("copied mode = %o, want 755", info.Mode().Perm())
	}
}

func TestCopyExecutableSameFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "binary")
	if err := os.WriteFile(path, []byte("binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := copyExecutable(path, path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "binary" {
		t.Errorf("same-file copy changed content to %q", data)
	}
}
