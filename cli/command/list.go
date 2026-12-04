package command

import (
  "fmt"
  "github.com/jarmo/secrets/vault"
  "github.com/jarmo/secrets-cli/v10/cli/vaultfile"
)

type List struct {
  Filter string
  VaultPath string
  VaultName string
  UsersDirectory string
  Raw bool
}

func (command List) Execute() {
  openedVault := vaultfile.Open(vaultfile.Path(command.VaultName, command.VaultPath), command.UsersDirectory)
  for _, secret := range vault.List(openedVault.Secrets, command.Filter) {
    fmt.Println(displaySecret(secret.String(), command.Raw))
  }
}

