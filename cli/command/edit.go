package command

import (
  "fmt"
  "os"
  "github.com/satori/go.uuid"
  "github.com/jarmo/secrets/storage"
  "github.com/jarmo/secrets-cli/v7/input"
  "github.com/jarmo/secrets-cli/v7/cli/vaultfile"
)

type Edit struct {
  Id uuid.UUID
  VaultPath string
  VaultName string
  UsersDirectory string
}

func (command Edit) Execute() {
  vaultPath := vaultfile.Path(command.VaultName, command.VaultPath)
  privateKey := vaultfile.Authorize(vaultPath, command.UsersDirectory)
  newName := input.Ask(fmt.Sprintf("Enter new name: "))
  newValue := input.AskMultiline("Enter new value:\n")
  editedSecret, err := storage.EditSecret(vaultPath, privateKey, command.Id, newName, newValue)
  if err != nil {
    fmt.Fprintln(os.Stderr, err)
    os.Exit(1)
  }
  fmt.Printf("Edited: %s (%s)\n", editedSecret.Name, editedSecret.Id)
}

