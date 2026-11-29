package command

import (
	"crypto/ecdh"
	"fmt"
	"os"

	"github.com/jarmo/secrets-cli/v7/cli/vaultfile"
	"github.com/jarmo/secrets-cli/v7/storage/path"
	"github.com/jarmo/secrets/user"
	"github.com/jarmo/secrets/storage"
)

type UserAdd struct {
	Username         string
	VaultName       string
	VaultPath        string
	UsersDirectory string
}

func (command UserAdd) Execute() {
	directory, err := path.UsersDirectory(command.UsersDirectory)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	vaultPath := vaultfile.Path(command.VaultName, command.VaultPath)
	openedVault := vaultfile.Open(vaultPath, directory)
	err = addUserForUser(vaultPath, directory, command.Username, openedVault.PrivateKey())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("User %s added to vault!\n", command.Username)
}

func addUserForUser(vaultPath, directory, username string, privateKey *ecdh.PrivateKey) error {
	userRecord, err := user.Load(directory, username)
	if err != nil {
		return err
	}
	return storage.AssociateUserForUser(vaultPath, privateKey, userRecord.Identity)
}
