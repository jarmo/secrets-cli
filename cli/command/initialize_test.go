package command

import (
  "encoding/json"
  "os"
  "path/filepath"
  "testing"

  "github.com/jarmo/secrets/user"
  "github.com/jarmo/secrets/storage"
  "github.com/jarmo/secrets-cli/v11/storage/path"
)

func TestInitializeExecuteUsesConfiguredUsersDirectory(t *testing.T) {
  configHome := t.TempDir()
  t.Setenv("XDG_CONFIG_HOME", configHome)
  configDirectory := filepath.Join(configHome, "secrets")
  if err := os.MkdirAll(configDirectory, 0700); err != nil {
    t.Fatal(err)
  }
  directory := filepath.Join(t.TempDir(), "users")
  if err := user.Register(directory, "alice", []byte("alice-password")); err != nil {
    t.Fatal(err)
  }
  vaultsDirectory := t.TempDir()
  config, err := json.Marshal(map[string]string{"UsersDir": directory, "VaultsDir": vaultsDirectory})
  if err != nil {
    t.Fatal(err)
  }
  if err := os.WriteFile(filepath.Join(configDirectory, "config.json"), config, 0600); err != nil {
    t.Fatal(err)
  }
  vaultPath := filepath.Join(vaultsDirectory, "personal.json")
  stdin, err := os.CreateTemp(t.TempDir(), "stdin")
  if err != nil {
    t.Fatal(err)
  }
  defer stdin.Close()
  if _, err := stdin.WriteString("alice\n"); err != nil {
    t.Fatal(err)
  }
  if _, err := stdin.Seek(0, 0); err != nil {
    t.Fatal(err)
  }
  previousStdin := os.Stdin
  os.Stdin = stdin
  defer func() { os.Stdin = previousStdin }()
  Initialize{VaultName: "personal"}.Execute()
  if configuredPath, err := path.Get("personal"); err != nil || configuredPath != vaultPath {
    t.Fatalf("Vault was not discovered: %q, %v", configuredPath, err)
  }
  if actual, err := os.ReadFile(filepath.Join(configDirectory, "config.json")); err != nil || string(actual) != string(config) {
    t.Fatalf("Configuration changed: %q, %v", actual, err)
  }
  if actual, err := path.UsersDirectory(""); err != nil || actual != directory {
    t.Fatal("Configured users directory changed")
  }
  _, privateKey, err := user.Authenticate(directory, "alice", []byte("alice-password"))
  if err != nil {
    t.Fatal(err)
  }
  if _, err := storage.ReadForUser(vaultPath, privateKey); err != nil {
    t.Fatal(err)
  }
}
