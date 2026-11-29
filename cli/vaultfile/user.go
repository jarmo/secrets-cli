package vaultfile

import (
	"crypto/ecdh"
	"fmt"
	"os"

	"github.com/jarmo/secrets-cli/v8/input"
	"github.com/jarmo/secrets-cli/v8/storage/path"
	"github.com/jarmo/secrets/user"
	"github.com/jarmo/secrets/secret"
	"github.com/jarmo/secrets/storage"
)

type Vault struct {
	Secrets    []secret.Secret
	privateKey *ecdh.PrivateKey
}

func Open(vaultPath, usersDirectory string) Vault {
	privateKey := AskUserKey(usersDirectory)
	vault, err := openWithKey(vaultPath, privateKey)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return vault
}

// Authorize verifies vault membership without loading a snapshot of its secrets.
// Mutations authenticate the latest ciphertext again while holding the lock.
func Authorize(vaultPath, usersDirectory string) *ecdh.PrivateKey {
	privateKey := AskUserKey(usersDirectory)
	if err := storage.CanAccessForUser(vaultPath, privateKey); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return privateKey
}

// AskUserKey authenticates the acting account without opening a vault.
func AskUserKey(usersDirectory string) *ecdh.PrivateKey {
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
	return openWithKey(vaultPath, privateKey)
}

func authenticate(username, usersDirectory string, password []byte) (*ecdh.PrivateKey, error) {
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

func openWithKey(vaultPath string, privateKey *ecdh.PrivateKey) (Vault, error) {
	secrets, err := storage.ReadForUser(vaultPath, privateKey)
	if err != nil {
		return Vault{}, err
	}
	return Vault{Secrets: secrets, privateKey: privateKey}, nil
}

func (vault Vault) PrivateKey() *ecdh.PrivateKey {
	return vault.privateKey
}

func clearPassword(password []byte) {
	for i := range password {
		password[i] = 0
	}
}
