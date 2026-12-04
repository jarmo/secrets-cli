package command

import (
  "fmt"
  "os"
  "github.com/jarmo/secrets/storage"
  "github.com/jarmo/secrets-cli/v11/cli/vaultfile"
  "github.com/jarmo/secrets-cli/v11/input"
)

type Add struct {
  Name string
  VaultPath string
  VaultName string
  UsersDirectory string
  Raw bool
}

func (command Add) Execute() {
  vaultPath := vaultfile.Path(command.VaultName, command.VaultPath)
  privateKey := vaultfile.Authorize(vaultPath, command.UsersDirectory)
  secretName := command.Name
  secretValue := input.AskMultiline(fmt.Sprintf("Enter value for '%s':\n", displaySecret(command.Name, command.Raw)))
  newSecret, err := storage.AddSecret(vaultPath, privateKey, secretName, secretValue)
  if err != nil {
    fmt.Fprintln(os.Stderr, err)
    os.Exit(1)
  }
  fmt.Printf("Added: %s (%s)\n", displaySecret(newSecret.Name, command.Raw), newSecret.Id)
}

