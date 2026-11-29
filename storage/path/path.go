package path

import (
  "path/filepath"
  "github.com/pinzolo/xdgdir"
  "github.com/jarmo/secrets/storage/path"
  "github.com/jarmo/secrets/user"
)

func Get(vault string) (string, error) {
  if vaultPath, err := path.Get(configurationPath(), vault); err != nil {
    return "", err
  } else {
    return vaultPath, nil
  }
}

func NewVaultPath(name string) (string, error) {
  return path.NewVaultPath(configurationPath(), name)
}

func VaultPaths() ([]string, error) {
  return path.VaultPaths(configurationPath())
}

func configurationPath() string {
  xdgApp := xdgdir.NewApp("secrets")
  xdgConfigurationFilePath, err := xdgApp.ConfigFile("config.json")
  if err != nil {
    panic(err)
  }

  return xdgConfigurationFilePath
}

func UsersDirectory() string {
  directory, err := path.UsersDirectory(configurationPath())
  if err != nil {
    panic(err)
  }
  if directory != "" {
    return directory
  }
  return user.DefaultDirectory(filepath.Dir(configurationPath()))
}

func VaultNames() ([]string, error) {
  return path.VaultNames(configurationPath())
}
