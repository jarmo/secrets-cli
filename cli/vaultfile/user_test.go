package vaultfile

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/jarmo/secrets/crypto"
	"github.com/jarmo/secrets/user"
	"github.com/jarmo/secrets/secret"
	"github.com/jarmo/secrets/storage"
)

func TestOpenWithUserCredentialsReadsAndWrites(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "users")
	if err := user.Register(directory, "alice", []byte("alice-password")); err != nil {
		t.Fatal(err)
	}
	vaultPath := filepath.Join(t.TempDir(), "vault.json")
	alice, err := user.Load(directory, "alice")
	if err != nil {
		t.Fatal(err)
	}
	if err := storage.InitializeForUser(vaultPath, alice.Identity); err != nil {
		t.Fatal(err)
	}
	openedVault, err := OpenWithPassword(vaultPath, "alice", directory, []byte("alice-password"))
	if err != nil || openedVault.PrivateKey() == nil {
		t.Fatalf("User cannot open vault: %v", err)
	}
	if err := openedVault.Write([]secret.Secret{secret.New("service", "token")}); err != nil {
		t.Fatal(err)
	}
	openedAgain, err := OpenWithPassword(vaultPath, "alice", directory, []byte("alice-password"))
	if err != nil || len(openedAgain.Secrets) != 1 || openedAgain.Secrets[0].Value != "token" {
		t.Fatalf("User cannot read updated vault: %v", err)
	}
	if _, err := OpenWithPassword(vaultPath, "", directory, []byte("vault-password")); err == nil {
		t.Fatal("Missing user was accepted")
	}
	if _, err := OpenWithPassword(vaultPath, "alice", directory, []byte("wrong-password")); err == nil {
		t.Fatal("Incorrect user password was accepted")
	}
	if err := user.Register(directory, "bob", []byte("bob-password")); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenWithPassword(vaultPath, "bob", directory, []byte("bob-password")); err == nil {
		t.Fatal("User without vault access was accepted")
	}
}

func TestOpenRejectsLegacyVaults(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "users")
	password := []byte("alice-password")
	if err := user.Register(directory, "alice", password); err != nil {
		t.Fatal(err)
	}
	alice, err := user.Load(directory, "alice")
	if err != nil {
		t.Fatal(err)
	}
	vaultPath := filepath.Join(t.TempDir(), "vault.json")
	if err := storage.InitializeForUser(vaultPath, alice.Identity); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(vaultPath)
	if err != nil {
		t.Fatal(err)
	}
	var vault struct {
		Version     int
		Data, Nonce string
		Users       []struct {
			Name       string
			VaultKey   string
			PublicKey  string
			PrivateKey crypto.Encrypted
		}
	}
	if err := json.Unmarshal(data, &vault); err != nil {
		t.Fatal(err)
	}
	// Add password-recipient fields to an otherwise accessible user vault.
	vault.Users[0].PublicKey = alice.Identity.PublicKey
	vault.Users[0].PrivateKey = alice.Identity.PrivateKey
	mixed, err := json.Marshal(vault)
	if err != nil {
		t.Fatal(err)
	}
	for name, contents := range map[string][]byte{"original format": []byte(`{"Data":"old","Nonce":"old","Salt":"old"}`), "mixed format": mixed} {
		t.Run(name, func(t *testing.T) {
			if err := os.WriteFile(vaultPath, contents, 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := OpenWithPassword(vaultPath, "alice", directory, password); !errors.Is(err, crypto.ErrLegacyVault) {
				t.Fatalf("Expected legacy vault rejection, got %v", err)
			}
		})
	}
}
