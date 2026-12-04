package command

import (
	"fmt"
	"os"

	"github.com/jarmo/secrets-cli/v10/cli/vaultfile"
	"github.com/jarmo/secrets-cli/v10/storage/path"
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
	privateKey := vaultfile.AskUserKey(directory)
	err = storage.AssociateUsername(vaultPath, privateKey, directory, command.Username)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	vaultfile.MigrateVault(vaultPath, directory, privateKey)
	fmt.Printf("User %s added to vault!\n", command.Username)
}
