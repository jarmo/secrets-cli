package command

import (
	"fmt"
	"os"

	"github.com/jarmo/secrets-cli/v10/cli/vaultfile"
	"github.com/jarmo/secrets-cli/v10/input"
	"github.com/jarmo/secrets-cli/v10/storage/path"
	"github.com/jarmo/secrets/storage"
	"github.com/jarmo/secrets/user"
)

type UserRemove struct {
	Username       string
	RemoveUnknown  bool
	VaultName      string
	VaultPath      string
	UsersDirectory string
}

func (command UserRemove) Execute() {
	if command.Username != "" || !command.RemoveUnknown {
		if err := user.ValidateUsername(command.Username); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	directory, err := path.UsersDirectory(command.UsersDirectory)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	vaultPath := vaultfile.Path(command.VaultName, command.VaultPath)
	privateKey := vaultfile.AskUserKey(directory)
	if command.RemoveUnknown {
		// Do not hold a filesystem lock while waiting for confirmation. The
		// confirmation applies to every unresolved recipient at execution time.
		fmt.Fprintln(os.Stderr, "Warning: all unresolved vault recipients will lose access, including legitimate users whose account files are missing, invalid or not synchronized.")
		if command.Username != "" {
			fmt.Fprintf(os.Stderr, "User %s will also be removed.\n", command.Username)
		}
		if !confirmUnknownRemoval(input.Ask("Type yes to confirm removal of all unresolved recipients: ")) {
			fmt.Fprintln(os.Stderr, "Removal cancelled; no changes were made.")
			os.Exit(1)
		}
	}
	report, err := storage.RemoveUserForUserWithReport(vaultPath, directory, command.Username, privateKey, command.RemoveUnknown)
	printMembershipWarnings(os.Stderr, report)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if storage.CanAccessForUser(vaultPath, privateKey) == nil {
		vaultfile.MigrateVault(vaultPath, directory, privateKey)
	}
	if command.Username != "" {
		fmt.Printf("User %s removed from vault!\n", command.Username)
	}
	if command.RemoveUnknown {
		fmt.Printf("Unknown vault recipients removed: %d\n", report.UnknownRemoved)
	}
}

func confirmUnknownRemoval(answer string) bool { return answer == "yes" }
