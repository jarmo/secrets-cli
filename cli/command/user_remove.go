package command

import (
	"fmt"
	"os"

	"github.com/jarmo/secrets-cli/v7/cli/vaultfile"
	"github.com/jarmo/secrets-cli/v7/storage/path"
	"github.com/jarmo/secrets/storage"
)

type UserRemove struct {
	Username         string
	VaultName       string
	VaultPath        string
	UsersDirectory string
}

func (command UserRemove) Execute() {
	directory, err := path.UsersDirectory(command.UsersDirectory)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	vaultPath := vaultfile.Path(command.VaultName, command.VaultPath)
	openedVault := vaultfile.Open(vaultPath, directory)
	err = storage.RemoveUserForUser(vaultPath, directory, command.Username, openedVault.PrivateKey())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("User %s removed from vault!\n", command.Username)
}
