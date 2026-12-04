package command

import (
	"fmt"
	"os"

	"github.com/jarmo/secrets-cli/v10/input"
	"github.com/jarmo/secrets-cli/v10/storage/path"
	"github.com/jarmo/secrets/storage"
	"github.com/jarmo/secrets/user"
)

type UserDestroy struct {
	Username       string
	UsersDirectory string
}

func (command UserDestroy) Execute() {
	username, password, err := input.AskCredentials()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := command.destroy(username, password); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("User %s destroyed!\n", command.Username)
}

func (command UserDestroy) destroy(username string, password []byte) error {
	defer func() {
		for i := range password {
			password[i] = 0
		}
	}()
	directory, err := path.UsersDirectory(command.UsersDirectory)
	if err != nil {
		return err
	}
	_, privateKey, err := user.Authenticate(directory, username, password)
	if err != nil {
		return err
	}
	vaultPaths, err := path.VaultPaths()
	if err != nil {
		return err
	}
	report, err := storage.DestroyUserWithReport(vaultPaths, directory, command.Username, privateKey)
	printMembershipWarnings(os.Stderr, report)
	return err
}
