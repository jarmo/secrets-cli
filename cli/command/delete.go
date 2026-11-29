package command

import (
  "fmt"
  "os"
  "github.com/satori/go.uuid"
  "github.com/jarmo/secrets/storage"
  "github.com/jarmo/secrets-cli/v7/cli/vaultfile"
)

type Delete struct {
  Id uuid.UUID
  VaultPath string
  VaultName string
  UsersDirectory string
}

func (command Delete) Execute() {
  vaultPath := vaultfile.Path(command.VaultName, command.VaultPath)
  privateKey := vaultfile.Authorize(vaultPath, command.UsersDirectory)
  deletedSecret, err := storage.DeleteSecret(vaultPath, privateKey, command.Id)
  if err != nil {
    fmt.Fprintln(os.Stderr, err)
    os.Exit(1)
  }
  fmt.Printf("Deleted: %s (%s)\n", deletedSecret.Name, deletedSecret.Id)
}

