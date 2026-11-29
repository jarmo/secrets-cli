package vaultfile

import (
	"crypto/ecdh"
	"fmt"
	"os"

	"github.com/jarmo/secrets-cli/v7/input"
	"github.com/jarmo/secrets-cli/v7/storage/path"
	"github.com/jarmo/secrets/user"
	"github.com/jarmo/secrets/secret"
	"github.com/jarmo/secrets/storage"
)

type Vault struct {
	Secrets    []secret.Secret
	path       string
	privateKey *ecdh.PrivateKey
}

func Open(vaultPath, usersDirectory string) Vault {
	username, password, err := input.AskCredentials()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer clearPassword(password)
	vault, err := OpenWithPassword(vaultPath, username, usersDirectory, password)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return vault
}

func OpenWithPassword(vaultPath, username, usersDirectory string, password []byte) (Vault, error) {
	if username == "" {
		return Vault{}, fmt.Errorf("A username is required")
	}
	usersDirectory, err := path.UsersDirectory(usersDirectory)
	if err != nil {
		return Vault{}, err
	}
	_, privateKey, err := user.Authenticate(usersDirectory, username, password)
	if err != nil {
		return Vault{}, err
	}
	secrets, err := storage.ReadForUser(vaultPath, privateKey)
	if err != nil {
		return Vault{}, err
	}
	return Vault{Secrets: secrets, path: vaultPath, privateKey: privateKey}, nil
}

func (vault Vault) Write(secrets []secret.Secret) error {
	return storage.WriteForUser(vault.path, vault.privateKey, secrets)
}

func (vault Vault) PrivateKey() *ecdh.PrivateKey {
	return vault.privateKey
}

func clearPassword(password []byte) {
	for i := range password {
		password[i] = 0
	}
}
