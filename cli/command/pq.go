package command

import (
	"fmt"
	"io"
	"os"

	"github.com/jarmo/secrets-cli/v10/cli/vaultfile"
	clipath "github.com/jarmo/secrets-cli/v10/storage/path"
	"github.com/jarmo/secrets/storage"
	"github.com/jarmo/secrets/storage/path"
	"github.com/jarmo/secrets/user"
)

// PQStatus reads formats only. It never prompts for credentials or changes files.
type PQStatus struct {
	VaultName, VaultPath, UsersDirectory string
}

// PQMigrate upgrades the acting account and attempts all accessible selected
// vaults. It never removes recipients, including unresolved accounts.
type PQMigrate struct {
	VaultName, VaultPath, UsersDirectory string
}

func selectedVaults(name, customPath string) ([]path.VaultFile, error) {
	if customPath != "" {
		return []path.VaultFile{{Name: customPath, Path: customPath}}, nil
	}
	source := path.VaultSource{}
	if name != "" {
		resolved, err := source.Get(name)
		if err != nil {
			return nil, err
		}
		return []path.VaultFile{{Name: name, Path: resolved}}, nil
	}
	return source.Vaults()
}

func (command PQStatus) Execute() {
	directory, err := clipath.UsersDirectory(command.UsersDirectory)
	if err == nil {
		var vaults []path.VaultFile
		vaults, err = selectedVaults(command.VaultName, command.VaultPath)
		if err == nil {
			err = printPQStatus(os.Stdout, directory, vaults)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func printPQStatus(output io.Writer, directory string, vaults []path.VaultFile) error {
	accounts, issues, err := user.ScanAccounts(directory)
	if err != nil {
		return err
	}
	pending, err := user.ListPending(directory)
	if err != nil {
		return err
	}
	fmt.Fprintln(output, "Accounts (record format):")
	for _, account := range accounts {
		status := "legacy; password login required"
		if account.Version == 2 {
			status = "hybrid"
		}
		fmt.Fprintf(output, "  %q: %s\n", account.Username, status)
	}
	for _, username := range pending {
		fmt.Fprintf(output, "  %q: pending activation\n", username)
	}
	for _, issue := range issues {
		fmt.Fprintf(output, "  %q: invalid or unavailable\n", issue.Filename)
	}
	invalid := len(issues) != 0
	fmt.Fprintln(output, "Vaults (record format, not authenticated):")
	for _, vault := range vaults {
		version, err := storage.VaultFormat(vault.Path)
		switch {
		case err != nil:
			invalid = true
			fmt.Fprintf(output, "  %q: invalid, unavailable or unsupported\n", vault.Name)
		case version == 3:
			fmt.Fprintf(output, "  %q: hybrid\n", vault.Name)
		default:
			fmt.Fprintf(output, "  %q: legacy; migration required\n", vault.Name)
		}
	}
	if invalid {
		return fmt.Errorf("Some records could not be inspected")
	}
	return nil
}

func (command PQMigrate) Execute() {
	directory, err := clipath.UsersDirectory(command.UsersDirectory)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	vaults, err := selectedVaults(command.VaultName, command.VaultPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	key := vaultfile.AskUserKey(directory)
	fmt.Println("Acting account: hybrid")
	incomplete := false
	explicit := command.VaultName != "" || command.VaultPath != ""
	for _, vault := range vaults {
		if _, err := storage.VaultFormat(vault.Path); err != nil {
			fmt.Printf("%q: invalid, unavailable or unsupported\n", vault.Name)
			incomplete = true
			continue
		}
		if err := storage.CanAccessForUser(vault.Path, key); err != nil {
			fmt.Printf("%q: no access or invalid wrapped key\n", vault.Name)
			if explicit {
				incomplete = true
			}
			continue
		}
		result, err := storage.MigrateVault(vault.Path, directory, key)
		switch {
		case err != nil:
			fmt.Printf("%q: migration failed: %q\n", vault.Name, err.Error())
			incomplete = true
		case result.Migrated:
			fmt.Printf("%q: migrated\n", vault.Name)
		case result.Version == 3:
			fmt.Printf("%q: already hybrid\n", vault.Name)
		default:
			fmt.Printf("%q: waiting for account upgrades: %q; unresolved recipients: %d\n", vault.Name, result.WaitingFor, result.UnknownRecipients)
			incomplete = true
		}
	}
	if incomplete {
		os.Exit(1)
	}
}
