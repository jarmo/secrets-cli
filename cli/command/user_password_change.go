package command

import (
	"fmt"
	"os"

	"github.com/jarmo/secrets-cli/v10/input"
	"github.com/jarmo/secrets-cli/v10/storage/path"
	"github.com/jarmo/secrets/user"
)

type UserPasswordChange struct {
	Username       string
	UsersDirectory string
}

func (command UserPasswordChange) Execute() {
	if err := command.run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("User password successfully changed! Enrolled passkeys must be added again. The account key has not been rotated.")
}

func (command UserPasswordChange) run() error {
	currentPassword := input.AskPassword("Enter current user password: ")
	newPassword := input.AskPassword("Enter new user password: ")
	confirmation := input.AskPassword("Enter new user password again: ")
	defer func() {
		for _, password := range [][]byte{currentPassword, newPassword, confirmation} {
			for i := range password {
				password[i] = 0
			}
		}
	}()

	directory, err := path.UsersDirectory(command.UsersDirectory)
	if err != nil {
		return err
	}
	return changeUserPassword(directory, command.Username, currentPassword, newPassword, confirmation)
}

func changeUserPassword(directory, username string, currentPassword, newPassword, confirmation []byte) error {
	if err := user.ValidatePasswordChange(currentPassword, newPassword, confirmation); err != nil {
		return err
	}
	return user.ChangePassword(directory, username, currentPassword, newPassword)
}
