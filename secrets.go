package main

import (
  "os"
  "github.com/jarmo/secrets-cli/v9/cli"
)

const VERSION = "9.0.1"

var version = "v" + VERSION

func main() {
  cli.Command("secrets " + version, os.Args[1:]).Execute()
}

