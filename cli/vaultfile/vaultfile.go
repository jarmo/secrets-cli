package vaultfile

import (
  "fmt"
  "os"
  "github.com/jarmo/secrets-cli/v7/storage/path"
)

func Path(alias string, customPath string) string {
  if customPath != "" {
    return customPath
  } else {
    vaultPath, err := path.Get(alias)
    if err != nil {
      fmt.Println(err)
      os.Exit(1)
    }

    return vaultPath
  }
}

