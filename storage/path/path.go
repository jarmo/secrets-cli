package path

import "github.com/jarmo/secrets/storage/path"

func Get(vault string) (string, error) {
  return path.Get("", vault)
}

func NewVaultPath(name string) (string, error) {
  return path.NewVaultPath("", name)
}

func VaultPaths() ([]string, error) {
  return path.VaultPaths("")
}

func UsersDirectory(override string) (string, error) {
  return path.ResolveUsersDirectory("", override)
}

func VaultNames() ([]string, error) {
  return path.VaultNames("")
}
