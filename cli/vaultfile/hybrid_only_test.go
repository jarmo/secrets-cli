package vaultfile

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/jarmo/secrets/crypto"
	"github.com/jarmo/secrets/user"
)

func TestLegacyAccountAndVaultRejected(t *testing.T) {
	users := filepath.Join(t.TempDir(), "users")
	if err := os.Mkdir(users, 0700); err != nil {
		t.Fatal(err)
	}
	accountPath := filepath.Join(users, "bob.json")
	vault := filepath.Join(t.TempDir(), "personal.json")
	for name, dest := range map[string]string{"bob.json": accountPath, "personal.json": vault} {
		data, err := os.ReadFile(filepath.Join("testdata", "pq-legacy", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dest, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	account, err := os.ReadFile(accountPath)
	if err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(vault)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := OpenWithPassword(vault, "bob", users, []byte("bob-legacy-password")); err == nil {
		t.Fatal("Legacy account authenticated")
	}
	if after, err := os.ReadFile(accountPath); err != nil || !bytes.Equal(account, after) {
		t.Fatal("Legacy account changed", err)
	}
	if err := user.Register(users, "alice", []byte("alice-password")); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenWithPassword(vault, "alice", users, []byte("alice-password")); !errors.Is(err, crypto.ErrLegacyVault) {
		t.Fatalf("Expected legacy vault rejection: %v", err)
	}
	if after, err := os.ReadFile(vault); err != nil || !bytes.Equal(before, after) {
		t.Fatal("Legacy vault changed", err)
	}
}
