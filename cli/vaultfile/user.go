package vaultfile

import (
	"fmt"
	"os"

	"github.com/jarmo/secrets-cli/v10/input"
	"github.com/jarmo/secrets-cli/v10/storage/path"
	"github.com/jarmo/secrets/crypto"
	"github.com/jarmo/secrets/secret"
	"github.com/jarmo/secrets/storage"
	"github.com/jarmo/secrets/user"
)

type Vault struct {
	Secrets    []secret.Secret
	privateKey *crypto.IdentityPrivateKey
}

func Open(vaultPath, usersDirectory string) Vault {
	privateKey := AskUserKey(usersDirectory)
	vault, err := openWithKey(vaultPath, usersDirectory, privateKey)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return vault
}

// Authorize verifies vault membership without loading a snapshot of its secrets.
// Mutations authenticate the latest ciphertext again while holding the lock.
func Authorize(vaultPath, usersDirectory string) *crypto.IdentityPrivateKey {
	privateKey := AskUserKey(usersDirectory)
	if err := storage.CanAccessForUser(vaultPath, privateKey); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	MigrateVault(vaultPath, usersDirectory, privateKey)
	return privateKey
}

// AskUserKey authenticates the acting account without opening a vault.
func AskUserKey(usersDirectory string) *crypto.IdentityPrivateKey {
	username, password, err := input.AskCredentials()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer clearPassword(password)
	privateKey, err := authenticate(username, usersDirectory, password)
	if err != nil {
		clearPassword(password)
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return privateKey
}

func OpenWithPassword(vaultPath, username, usersDirectory string, password []byte) (Vault, error) {
	privateKey, err := authenticate(username, usersDirectory, password)
	if err != nil {
		return Vault{}, err
	}
	return openWithKey(vaultPath, usersDirectory, privateKey)
}

func authenticate(username, usersDirectory string, password []byte) (*crypto.IdentityPrivateKey, error) {
	if username == "" {
		return nil, fmt.Errorf("A username is required")
	}
	usersDirectory, err := path.UsersDirectory(usersDirectory)
	if err != nil {
		return nil, err
	}
	_, privateKey, err := user.Authenticate(usersDirectory, username, password)
	return privateKey, err
}

func openWithKey(vaultPath, usersDirectory string, privateKey *crypto.IdentityPrivateKey) (Vault, error) {
	directory, err := path.UsersDirectory(usersDirectory)
	if err != nil {
		return Vault{}, err
	}
	secrets, migrationErr, err := storage.ReadForUserWithMigration(vaultPath, directory, privateKey)
	if migrationErr != nil {
		fmt.Fprintln(os.Stderr, "Warning: unable to migrate vault to post-quantum format; run pq-migrate for details.")
	}
	if err != nil {
		return Vault{}, err
	}
	return Vault{Secrets: secrets, privateKey: privateKey}, nil
}

// MigrateVault attempts an opportunistic migration without making an otherwise
// successful operation fail. Use pq-migrate for actionable migration status.
func MigrateVault(vaultPath, usersDirectory string, privateKey *crypto.IdentityPrivateKey) {
	directory, err := path.UsersDirectory(usersDirectory)
	if err == nil {
		err = storage.MigrateVaultIfLegacy(vaultPath, directory, privateKey)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Warning: unable to migrate vault to post-quantum format; run pq-migrate for details.")
	}
}

func (vault Vault) PrivateKey() *crypto.IdentityPrivateKey {
	return vault.privateKey
}

func clearPassword(password []byte) {
	for i := range password {
		password[i] = 0
	}
}
