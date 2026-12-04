package vaultfile

import (
  "fmt"
  "os"
  "github.com/jarmo/secrets-cli/v10/storage/path"
)

func Path(vaultName string, customPath string) string {
  if customPath != "" {
    return customPath
  } else {
    if vaultName == "" {
      fmt.Fprintln(os.Stderr, "Specify --vault or --path")
      os.Exit(1)
    }
    vaultPath, err := path.Get(vaultName)
    if err != nil {
      fmt.Println(err)
      os.Exit(1)
    }

    return vaultPath
  }
}

