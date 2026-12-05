package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultClientID(t *testing.T) {
	if got := Default().ClientID; got != DefaultClientID {
		t.Errorf("Default().ClientID = %q, want %q", got, DefaultClientID)
	}
	if !ValidClientID(DefaultClientID) {
		t.Errorf("DefaultClientID %q is not a valid application ID", DefaultClientID)
	}
}

func TestEnvOverridesClientID(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	cfg := Default()
	cfg.ClientID = "123456789012345678"
	if err := Write(path, &cfg); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DISCORD_CLIENT_ID", "987654321098765432")

	loaded, _, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.ClientID != "987654321098765432" {
		t.Errorf("ClientID = %q, want the environment value", loaded.ClientID)
	}
}

func TestLoadWritesDefaultClientID(t *testing.T) {
	t.Setenv("DISCORD_CLIENT_ID", "")
	path := filepath.Join(t.TempDir(), "config.json")
	cfg, created, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !created {
		t.Error("Load did not create the config file")
	}
	if cfg.ClientID != DefaultClientID {
		t.Errorf("ClientID = %q, want %q", cfg.ClientID, DefaultClientID)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("config file not written: %v", err)
	}
}

func TestValidClientID(t *testing.T) {
	valid := []string{
		"123456789012345678",
		"1234567890123456789",
		"12345678901234567890",
	}
	for _, id := range valid {
		if !ValidClientID(id) {
			t.Errorf("%q should be valid", id)
		}
	}

	invalid := []string{
		"",
		"123",
		"1234567890123456",      // too short
		"123456789012345678901", // too long
		"12345678901234567a",
		" 123456789012345678",
		"MTIzNDU2Nzg5MDEyMzQ1Njc4.ABCDEF",
	}
	for _, id := range invalid {
		if ValidClientID(id) {
			t.Errorf("%q should be invalid", id)
		}
	}
}
