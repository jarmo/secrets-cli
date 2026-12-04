package command

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jarmo/secrets-cli/v11/storage/path"
	"github.com/jarmo/secrets/user"
	"github.com/jarmo/secrets/storage"
)

func TestUserDestroyRevokesConfiguredVaults(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	directory, err := path.UsersDirectory("")
	if err != nil {
		t.Fatal(err)
	}
	for _, username := range []string{"alice", "bob"} {
		if err := user.Register(directory, username, []byte(username+"-password")); err != nil {
			t.Fatal(err)
		}
	}
	alice, aliceKey, _ := user.Authenticate(directory, "alice", []byte("alice-password"))
	bob, bobKey, _ := user.Authenticate(directory, "bob", []byte("bob-password"))
	vaultPath, err := path.NewVaultPath("production")
	if err != nil {
		t.Fatal(err)
	}
	if err := storage.InitializeForUser(vaultPath, alice.Identity); err != nil {
		t.Fatal(err)
	}
	if err := storage.AssociateUserForUser(vaultPath, aliceKey, bob.Identity); err != nil {
		t.Fatal(err)
	}
	command := UserDestroy{Username: "BoB", UsersDirectory: directory}
	if err := command.destroy("alice", []byte("wrong-password")); err == nil {
		t.Fatal("Incorrect user password destroyed the account")
	}
	malformed := filepath.Join(filepath.Dir(vaultPath), "unexpected.json")
	if err := os.WriteFile(malformed, []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := command.destroy("alice", []byte("alice-password")); err == nil {
		t.Fatal("Destroyed user despite malformed discovered vault")
	}
	if _, err := storage.ReadForUser(vaultPath, bobKey); err != nil {
		t.Fatal("Revoked user before verifying all discovered vaults")
	}
	if err := os.Remove(malformed); err != nil {
		t.Fatal(err)
	}
	if err := command.destroy("ALICE", []byte("alice-password")); err != nil {
		t.Fatal(err)
	}
	if _, err := user.Load(directory, "bob"); !os.IsNotExist(err) {
		t.Fatalf("User account still exists: %v", err)
	}
	if _, err := storage.ReadForUser(vaultPath, bobKey); err == nil {
		t.Fatal("Destroyed user can still decrypt the vault")
	}
	if _, err := storage.ReadForUser(vaultPath, aliceKey); err != nil {
		t.Fatal(err)
	}
}
