package cli

import (
  "fmt"
  "os"
  "strings"
  "github.com/docopt/docopt-go"
  "github.com/google/uuid"
  "github.com/jarmo/secrets-cli/v10/cli/command"
)

func Command(version string, args []string) command.Executable {
  if len(args) >= 2 && args[0] == "__complete" {
    directory := ""
    if len(args) > 2 {
      directory = args[2]
    }
    return command.Completion{CandidateKind: args[1], UsersDirectory: directory}
  }
  arguments, err := parseArguments(docopt.DefaultParser, version, args)
  if err != nil {
    fmt.Fprintln(os.Stderr, err)
    os.Exit(1)
  }
  return createCommand(arguments)
}

func parseArguments(parser *docopt.Parser, version string, args []string) (map[string]interface{}, error) {
  // docopt accepts unique long-option prefixes; do not interpret the removed
  // --user flag as --users-dir.
  for _, arg := range args {
    if arg == "--" {
      break
    }
    if arg == "--user" || strings.HasPrefix(arg, "--user=") {
      return nil, fmt.Errorf("The --user option has been removed; enter your username when prompted")
    }
  }
  arguments, err := parser.ParseArgs(createUsage(), args, version)
  if err != nil { return nil, err }
  if arguments["edit"] == true || arguments["delete"] == true {
    if _, err := uuid.Parse(arguments["ID"].(string)); err != nil {
      return nil, fmt.Errorf("Invalid secret ID")
    }
  }
  return arguments, nil
}

func createUsage() string {
  return `secrets COMMAND [OPTIONS]

Usage:
  secrets (-h | --help)
  secrets (-v | --version)
  secrets list [FILTER] [--raw] [--users-dir=USERS_DIR] [--vault=VAULT_NAME | --path=VAULT_PATH]
  secrets add NAME [--raw] [--users-dir=USERS_DIR] [--vault=VAULT_NAME | --path=VAULT_PATH]
  secrets edit ID [--raw] [--users-dir=USERS_DIR] [--vault=VAULT_NAME | --path=VAULT_PATH]
  secrets delete ID [--raw] [--users-dir=USERS_DIR] [--vault=VAULT_NAME | --path=VAULT_PATH]
  secrets user-password-change USER [--users-dir=USERS_DIR]
  secrets initialize (--vault=VAULT_NAME | --path=VAULT_PATH) [--users-dir=USERS_DIR]
  secrets user-create USER [--users-dir=USERS_DIR]
  secrets user-activate USER [--users-dir=USERS_DIR]
  secrets user-add USER [--vault=VAULT_NAME | --path=VAULT_PATH] [--users-dir=USERS_DIR]
  secrets user-list [--vault=VAULT_NAME | --path=VAULT_PATH] [--users-dir=USERS_DIR]
  secrets user-remove (USER [--remove-unknown] | --remove-unknown) [--vault=VAULT_NAME | --path=VAULT_PATH] [--users-dir=USERS_DIR]
  secrets user-destroy USER [--users-dir=USERS_DIR]
  secrets pq-status [--vault=VAULT_NAME | --path=VAULT_PATH] [--users-dir=USERS_DIR]
  secrets pq-migrate [--vault=VAULT_NAME | --path=VAULT_PATH] [--users-dir=USERS_DIR]
  secrets completion (bash | zsh)

Options:
  --raw                  Do not escape control characters in terminal output.
  --remove-unknown       Also revoke all unresolved vault recipients (confirmation required).
  --vault VAULT_NAME     Vault name (filename without .json).
  --path VAULT_PATH      Vault path instead of --vault.
  --users-dir USERS_DIR    Optional user storage directory.
  -h --help              Show this screen.
  -v --version           Show version.`
}

func createCommand(arguments map[string]interface {}) command.Executable {
  vaultName := vaultName(arguments)
  vaultPath := vaultPath(arguments)
  usersDirectory, _ := arguments["--users-dir"].(string)

  if arguments["list"].(bool) {
    if filter, hasValue := arguments["FILTER"].(string); !hasValue {
      return command.List{Raw: arguments["--raw"] == true, Filter: "", VaultName: vaultName, VaultPath: vaultPath, UsersDirectory: usersDirectory}
    } else {
      return command.List{Raw: arguments["--raw"] == true, Filter: filter, VaultName: vaultName, VaultPath: vaultPath, UsersDirectory: usersDirectory}
    }
  } else if arguments["add"].(bool) {
    return command.Add{Raw: arguments["--raw"] == true, Name: arguments["NAME"].(string), VaultName: vaultName, VaultPath: vaultPath, UsersDirectory: usersDirectory}
  } else if arguments["edit"].(bool) {
    id, _ := uuid.Parse(arguments["ID"].(string))
    return command.Edit{Raw: arguments["--raw"] == true, Id: id, VaultName: vaultName, VaultPath: vaultPath, UsersDirectory: usersDirectory}
  } else if arguments["delete"].(bool) {
    id, _ := uuid.Parse(arguments["ID"].(string))
    return command.Delete{Raw: arguments["--raw"] == true, Id: id, VaultName: vaultName, VaultPath: vaultPath, UsersDirectory: usersDirectory}
  } else if arguments["user-password-change"].(bool) {
    return command.UserPasswordChange{Username: arguments["USER"].(string), UsersDirectory: usersDirectory}
  } else if arguments["user-create"].(bool) {
    directory, _ := arguments["--users-dir"].(string)
    return command.UserCreate{Username: arguments["USER"].(string), UsersDirectory: directory}
  } else if arguments["user-activate"].(bool) {
    directory, _ := arguments["--users-dir"].(string)
    return command.UserActivate{Username: arguments["USER"].(string), UsersDirectory: directory}
  } else if arguments["user-add"].(bool) {
    directory, _ := arguments["--users-dir"].(string)
    return command.UserAdd{Username: arguments["USER"].(string), VaultName: vaultName, VaultPath: vaultPath, UsersDirectory: directory}
  } else if arguments["user-list"].(bool) {
    directory, _ := arguments["--users-dir"].(string)
    return command.UserList{VaultName: vaultName, VaultPath: vaultPath, UsersDirectory: directory}
  } else if arguments["user-remove"].(bool) {
    directory, _ := arguments["--users-dir"].(string)
    username, _ := arguments["USER"].(string)
    return command.UserRemove{Username: username, RemoveUnknown: arguments["--remove-unknown"] == true, VaultName: vaultName, VaultPath: vaultPath, UsersDirectory: directory}
  } else if arguments["user-destroy"].(bool) {
    return command.UserDestroy{Username: arguments["USER"].(string), UsersDirectory: usersDirectory}
  } else if arguments["pq-status"].(bool) {
    return command.PQStatus{VaultName: vaultName, VaultPath: vaultPath, UsersDirectory: usersDirectory}
  } else if arguments["pq-migrate"].(bool) {
    return command.PQMigrate{VaultName: vaultName, VaultPath: vaultPath, UsersDirectory: usersDirectory}
  } else if arguments["completion"].(bool) {
    if arguments["bash"].(bool) {
      return command.Completion{Shell: "bash"}
    }
    return command.Completion{Shell: "zsh"}
  } else if arguments["initialize"].(bool) {
    return command.Initialize{VaultName: vaultName, VaultPath: vaultPath, UsersDirectory: usersDirectory}
  } else {
    return nil
  }
}

func vaultPath(arguments map[string]interface {}) string {
  if vaultPath, hasValue := arguments["--path"].(string); hasValue {
    return vaultPath
  } else {
    return ""
  }
}

func vaultName(arguments map[string]interface {}) string {
  if vaultName, hasValue := arguments["--vault"].(string); hasValue {
    return vaultName
  } else {
    return ""
  }
}
