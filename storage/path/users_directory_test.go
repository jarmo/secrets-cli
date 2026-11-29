package path

import (
  "os"
  "path/filepath"
  "testing"
)

func TestUsersDirectoryPrefersConfiguration(t *testing.T) {
  configHome := t.TempDir()
  t.Setenv("XDG_CONFIG_HOME", configHome)
  directory := filepath.Join(configHome, "secrets")
  if err := os.MkdirAll(directory, 0700); err != nil {
    t.Fatal(err)
  }
  if actual, err := UsersDirectory(""); err != nil || actual != filepath.Join(directory, "users") {
    t.Fatalf("Unexpected default directory: %q, %v", actual, err)
  }
  configured := filepath.Join(t.TempDir(), "Dropbox", "users")
  contents := `{"UsersDir":"` + filepath.ToSlash(configured) + `"}`
  if err := os.WriteFile(filepath.Join(directory, "config.json"), []byte(contents), 0600); err != nil {
    t.Fatal(err)
  }
  if actual, err := UsersDirectory(""); err != nil || actual != configured {
    t.Fatalf("Unexpected configured directory: %q, %v", actual, err)
  }
}

func TestExplicitUsersDirectoryDoesNotRequireConfiguration(t *testing.T) {
  t.Setenv("XDG_CONFIG_HOME", "")
  t.Setenv("HOME", "")
  t.Setenv("USERPROFILE", "")
  override := t.TempDir()
  if actual, err := UsersDirectory(override); err != nil || actual != override {
    t.Fatalf("Unexpected override: %q, %v", actual, err)
  }
  if _, err := UsersDirectory(""); err == nil {
    t.Fatal("Expected an error without a home directory")
  }
  if _, err := VaultNames(); err == nil {
    t.Fatal("Expected a vault discovery error without a home directory")
  }
}
