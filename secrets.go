package main

import (
  "os"
  "github.com/jarmo/secrets-cli/v11/cli"
)

const VERSION = "11.1.1"

var version = "v" + VERSION

func main() {
  cli.Command("secrets " + version, os.Args[1:]).Execute()
}

