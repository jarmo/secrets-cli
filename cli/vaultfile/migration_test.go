package vaultfile

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jarmo/secrets/storage"
	"github.com/jarmo/secrets/user"
)

func TestLegacyVaultOpenAutomaticallyMigrates(t *testing.T) {
	directory := t.TempDir()
	users := filepath.Join(directory, "users")
	if err := os.Mkdir(users, 0700); err != nil {
		t.Fatal(err)
	}
	vault := filepath.Join(directory, "personal.json")
	for name, destination := range map[string]string{"bob.json": filepath.Join(users, "bob.json"), "personal.json": vault} {
		data, err := os.ReadFile(filepath.Join("testdata", "pq-legacy", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(destination, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	opened, err := OpenWithPassword(vault, "bob", users, []byte("bob-legacy-password"))
	if err != nil || len(opened.Secrets) != 1 || opened.Secrets[0].Value != "legacy secret value" || !opened.PrivateKey().Hybrid() {
		t.Fatalf("Open: %v", err)
	}
	account, err := user.Load(users, "bob")
	if err != nil || account.Version != 2 {
		t.Fatalf("Account not upgraded: %v", err)
	}
	if version, err := storage.VaultFormat(vault); err != nil || version != 3 {
		t.Fatalf("Vault not upgraded: %d %v", version, err)
	}
}
