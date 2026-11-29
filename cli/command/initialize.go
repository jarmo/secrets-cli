package command

import (
  "fmt"
  "os"
  "github.com/jarmo/secrets/user"
  "github.com/jarmo/secrets/storage"
  "github.com/jarmo/secrets-cli/v7/storage/path"
  "github.com/jarmo/secrets-cli/v7/input"
)

type Initialize struct {
  VaultPath string
  VaultName string
  UsersDirectory string
}

func (command Initialize) Execute() {
  directory, err := path.UsersDirectory(command.UsersDirectory)
  if err != nil {
    fmt.Fprintln(os.Stderr, err)
    os.Exit(1)
  }
  vaultPath := command.VaultPath
  if vaultPath == "" {
    vaultPath, err = path.NewVaultPath(command.VaultName)
    if err != nil {
      fmt.Fprintln(os.Stderr, err)
      os.Exit(1)
    }
  }
  username, err := input.AskUsername("Enter vault owner username: ")
  if err != nil {
    fmt.Fprintln(os.Stderr, err)
    os.Exit(1)
  }
  if err := initializeVault(vaultPath, directory, username); err != nil {
    fmt.Fprintln(os.Stderr, err)
    os.Exit(1)
  }
  fmt.Printf("Vault successfully created at %s!\n", vaultPath)
}

func initializeVault(vaultPath, usersDirectory, username string) error {
  record, err := user.Load(usersDirectory, username)
  if err != nil {
    return err
  }
  return storage.InitializeForUser(vaultPath, record.Identity)
}
