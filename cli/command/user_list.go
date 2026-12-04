package command

import (
	"fmt"
	"io"
	"os"
	"sort"

	"github.com/jarmo/secrets/crypto"
	"github.com/jarmo/secrets-cli/v10/cli/vaultfile"
	"github.com/jarmo/secrets-cli/v10/storage/path"
	"github.com/jarmo/secrets/storage"
)

type UserList struct {
	VaultName      string
	VaultPath      string
	UsersDirectory string
}

func (command UserList) Execute() {
	directory, err := path.UsersDirectory(command.UsersDirectory)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	vaultPath := vaultfile.Path(command.VaultName, command.VaultPath)
	privateKey := vaultfile.AskUserKey(directory)
	users, report, err := storage.ListUsersForUserWithReport(vaultPath, directory, privateKey)
	printMembershipWarnings(os.Stderr, report)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	vaultfile.MigrateVault(vaultPath, directory, privateKey)
	printUsers(os.Stdout, users)
}

func printUsers(output io.Writer, users []crypto.VaultUser) {
	sort.Slice(users, func(i, j int) bool { return users[i].Name < users[j].Name })
	for _, user := range users {
		fmt.Fprintln(output, user.Name)
	}
}
