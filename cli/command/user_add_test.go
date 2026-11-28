package command

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/jarmo/secrets/user"
	"github.com/jarmo/secrets/secret"
	"github.com/jarmo/secrets/storage"
)

func TestAddUser(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "users")
	setupCode, _, err := user.CreatePending(directory, "bob")
	if err != nil {
		t.Fatal(err)
	}
	vaultPath := filepath.Join(t.TempDir(), "production.json")
	if err := user.Register(directory, "alice", []byte("alice-password")); err != nil {
		t.Fatal(err)
	}
	alice, aliceKey, err := user.Authenticate(directory, "alice", []byte("alice-password"))
	if err != nil {
		t.Fatal(err)
	}
	if err := storage.InitializeForUser(vaultPath, alice.Identity); err != nil {
		t.Fatal(err)
	}
	if err := addUserForUser(vaultPath, directory, "bob", aliceKey); err == nil {
		t.Fatal("Pending user was granted access")
	}
	if err := user.Activate(directory, "bob", setupCode, []byte("bob-password")); err != nil {
		t.Fatal(err)
	}
	if err := addUserForUser(vaultPath, directory, "bob", nil); err == nil {
		t.Fatal("Missing user key granted access")
	}
	if err := addUserForUser(vaultPath, directory, "bob", aliceKey); err != nil {
		t.Fatal(err)
	}
	_, privateKey, err := user.Authenticate(directory, "bob", []byte("bob-password"))
	if err != nil {
		t.Fatal(err)
	}
	if err := storage.WriteForUser(vaultPath, privateKey, []secret.Secret{secret.New("api", "token")}); err != nil {
		t.Fatal(err)
	}
	entries, err := storage.ReadForUser(vaultPath, privateKey)
	if err != nil || len(entries) != 1 || entries[0].Value != "token" {
		t.Fatalf("User access broken: %v, %v", entries, err)
	}
	before, err := os.ReadFile(vaultPath)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(before, []byte(`"bob"`)) {
		t.Fatal("Vault file exposes user username")
	}
	if err := addUserForUser(vaultPath, directory, "bob", privateKey); err == nil {
		t.Fatal("Duplicate user association succeeded")
	}
	after, err := os.ReadFile(vaultPath)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("Duplicate association modified vault")
	}
}
