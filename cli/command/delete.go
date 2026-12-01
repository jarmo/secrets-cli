package command

import (
  "fmt"
  "os"
  "github.com/satori/go.uuid"
  "github.com/jarmo/secrets/storage"
  "github.com/jarmo/secrets-cli/v8/cli/vaultfile"
)

type Delete struct {
  Id uuid.UUID
  VaultPath string
  VaultName string
  UsersDirectory string
  Raw bool
}

func (command Delete) Execute() {
  vaultPath := vaultfile.Path(command.VaultName, command.VaultPath)
  privateKey := vaultfile.Authorize(vaultPath, command.UsersDirectory)
  deletedSecret, err := storage.DeleteSecret(vaultPath, privateKey, command.Id)
  if err != nil {
    fmt.Fprintln(os.Stderr, err)
    os.Exit(1)
  }
  fmt.Printf("Deleted: %s (%s)\n", displaySecret(deletedSecret.Name, command.Raw), deletedSecret.Id)
}

