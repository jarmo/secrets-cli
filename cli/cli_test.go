package cli

import (
  "testing"
  "github.com/docopt/docopt-go"
  "github.com/google/uuid"
  "github.com/jarmo/secrets-cli/v10/cli/command"
)

const version = "1.3.3.7"

func TestExecute_ListWithoutFilter(t *testing.T) {
  filter := ""

  switch parsedCommand := Command(version, []string{"list", filter}).(type) {
    case command.List:
      if parsedCommand.Filter != filter {
        t.Fatalf("Expected filter to be '%v' but was: '%v'", filter, parsedCommand.Filter)
      }
      if parsedCommand.VaultName != "" {
        t.Fatalf("Expected VaultName to be empty but was: '%v'", parsedCommand.VaultName)
      }
      if parsedCommand.VaultPath != "" {
        t.Fatalf("Expected VaultPath to be empty but was: '%v'", parsedCommand.VaultPath)
      }
    default:
      t.Fatalf("Got unexpected command: %T", parsedCommand)
  }
}

func TestExecute_ListWithoutFilterAndWithCustomVaultPath(t *testing.T) {
  filter := ""
  vaultPath := "/foo/bar/baz"

  switch parsedCommand := Command(version, []string{"list", "--path", vaultPath}).(type) {
    case command.List:
      if parsedCommand.Filter != filter {
        t.Fatalf("Expected filter to be '%v' but was: '%v'", filter, parsedCommand.Filter)
      }
      if parsedCommand.VaultName != "" {
        t.Fatalf("Expected VaultName to be empty but was: '%v'", parsedCommand.VaultName)
      }
      if parsedCommand.VaultPath != vaultPath {
        t.Fatalf("Expected VaultPath to be '%v' but was: '%v'", vaultPath, parsedCommand.VaultPath)
      }
    default:
      t.Fatalf("Got unexpected command: %T", parsedCommand)
  }
}

func TestExecute_ListWithoutFilterAndWithVaultName(t *testing.T) {
  filter := ""
  vaultName := "foo-bar"

  switch parsedCommand := Command(version, []string{"list", "--vault", vaultName}).(type) {
    case command.List:
      if parsedCommand.Filter != filter {
        t.Fatalf("Expected filter to be '%v' but was: '%v'", filter, parsedCommand.Filter)
      }
      if parsedCommand.VaultName != vaultName {
        t.Fatalf("Expected VaultName to be '%v' but was: '%v'", vaultName, parsedCommand.VaultName)
      }
      if parsedCommand.VaultPath != "" {
        t.Fatalf("Expected VaultPath to be empty but was: '%v'", parsedCommand.VaultPath)
      }
    default:
      t.Fatalf("Got unexpected command: %T", parsedCommand)
  }
}

func TestExecute_ListWithFilter(t *testing.T) {
  filter := "custom-filter"

  switch parsedCommand := Command(version, []string{"list", filter}).(type) {
    case command.List:
      if parsedCommand.Filter != filter {
        t.Fatalf("Expected filter to be '%v', but was '%v'", filter, parsedCommand.Filter)
      }
      if parsedCommand.VaultName != "" {
        t.Fatalf("Expected VaultName to be empty but was: '%v'", parsedCommand.VaultName)
      }
      if parsedCommand.VaultPath != "" {
        t.Fatalf("Expected VaultPath to be empty but was: '%v'", parsedCommand.VaultPath)
      }
    default:
      t.Fatalf("Got unexpected command: %T", parsedCommand)
  }
}

func TestExecute_ListWithFilterAndWithCustomVaultPath(t *testing.T) {
  filter := "custom-filter"
  vaultPath := "/foo/bar/baz"

  switch parsedCommand := Command(version, []string{"list", filter, "--path", vaultPath}).(type) {
    case command.List:
      if parsedCommand.Filter != filter {
        t.Fatalf("Expected filter to be '%v', but was '%v'", filter, parsedCommand.Filter)
      }
      if parsedCommand.VaultName != "" {
        t.Fatalf("Expected VaultName to be empty but was: '%v'", parsedCommand.VaultName)
      }
      if parsedCommand.VaultPath != vaultPath {
        t.Fatalf("Expected VaultPath to be '%v' but was: '%v'", vaultPath, parsedCommand.VaultPath)
      }
    default:
      t.Fatalf("Got unexpected command: %T", parsedCommand)
  }
}

func TestExecute_ListWithFilterAndWithVaultName(t *testing.T) {
  filter := "custom-filter"
  vaultName := "foo-bar"

  switch parsedCommand := Command(version, []string{"list", filter, "--vault", vaultName}).(type) {
    case command.List:
      if parsedCommand.Filter != filter {
        t.Fatalf("Expected filter to be '%v', but was '%v'", filter, parsedCommand.Filter)
      }
      if parsedCommand.VaultName != vaultName {
        t.Fatalf("Expected VaultName to be '%v' but was: '%v'", vaultName, parsedCommand.VaultName)
      }
      if parsedCommand.VaultPath != "" {
        t.Fatalf("Expected VaultPath to be empty but was: '%v'", parsedCommand.VaultPath)
      }
    default:
      t.Fatalf("Got unexpected command: %T", parsedCommand)
  }
}

func TestExecute_Add(t *testing.T) {
  name := "custom-name"

  switch parsedCommand := Command(version, []string{"add", name}).(type) {
    case command.Add:
      if parsedCommand.Name != name {
        t.Fatalf("Expected name to be '%v', but was '%v'", name, parsedCommand.Name)
      }
      if parsedCommand.VaultName != "" {
        t.Fatalf("Expected VaultName to be empty but was: '%v'", parsedCommand.VaultName)
      }
      if parsedCommand.VaultPath != "" {
        t.Fatalf("Expected VaultPath to be empty but was: '%v'", parsedCommand.VaultPath)
      }
    default:
      t.Fatalf("Got unexpected command: %T", parsedCommand)
  }
}

func TestExecute_AddWithCustomVaultPath(t *testing.T) {
  name := "custom-name"
  vaultPath := "/foo/bar/baz"

  switch parsedCommand := Command(version, []string{"add", name, "--path", vaultPath}).(type) {
    case command.Add:
      if parsedCommand.Name != name {
        t.Fatalf("Expected name to be '%v', but was '%v'", name, parsedCommand.Name)
      }
      if parsedCommand.VaultName != "" {
        t.Fatalf("Expected VaultName to be empty but was: '%v'", parsedCommand.VaultName)
      }
      if parsedCommand.VaultPath != vaultPath {
        t.Fatalf("Expected VaultPath to be '%v' but was: '%v'", vaultPath, parsedCommand.VaultPath)
      }
    default:
      t.Fatalf("Got unexpected command: %T", parsedCommand)
  }
}

func TestExecute_AddWithVaultName(t *testing.T) {
  name := "custom-name"
  vaultName := "foo-bar"

  switch parsedCommand := Command(version, []string{"add", name, "--vault", vaultName}).(type) {
    case command.Add:
      if parsedCommand.Name != name {
        t.Fatalf("Expected name to be '%v', but was '%v'", name, parsedCommand.Name)
      }
      if parsedCommand.VaultName != vaultName {
        t.Fatalf("Expected VaultName to be '%v' but was: '%v'", vaultName, parsedCommand.VaultName)
      }
      if parsedCommand.VaultPath != "" {
        t.Fatalf("Expected VaultPath to be empty but was: '%v'", parsedCommand.VaultPath)
      }
    default:
      t.Fatalf("Got unexpected command: %T", parsedCommand)
  }
}

func TestExecute_Edit(t *testing.T) {
  id := uuid.New()

  switch parsedCommand := Command(version, []string{"edit", id.String()}).(type) {
    case command.Edit:
      if parsedCommand.Id != id {
        t.Fatalf("Expected id to be '%v', but was '%v'", id, parsedCommand.Id)
      }
      if parsedCommand.VaultName != "" {
        t.Fatalf("Expected VaultName to be empty but was: '%v'", parsedCommand.VaultName)
      }
      if parsedCommand.VaultPath != "" {
        t.Fatalf("Expected VaultPath to be empty but was: '%v'", parsedCommand.VaultPath)
      }
    default:
      t.Fatalf("Got unexpected command: %T", parsedCommand)
  }
}

func TestExecute_EditWithCustomVaultPath(t *testing.T) {
  id := uuid.New()
  vaultPath := "/foo/bar/baz"

  switch parsedCommand := Command(version, []string{"edit", id.String(), "--path", vaultPath}).(type) {
    case command.Edit:
      if parsedCommand.Id != id {
        t.Fatalf("Expected id to be '%v', but was '%v'", id, parsedCommand.Id)
      }
      if parsedCommand.VaultName != "" {
        t.Fatalf("Expected VaultName to be empty but was: '%v'", parsedCommand.VaultName)
      }
      if parsedCommand.VaultPath != vaultPath {
        t.Fatalf("Expected VaultPath to be '%v' but was: '%v'", vaultPath, parsedCommand.VaultPath)
      }
    default:
      t.Fatalf("Got unexpected command: %T", parsedCommand)
  }
}

func TestExecute_EditWithVaultName(t *testing.T) {
  id := uuid.New()
  vaultName := "foo-bar"

  switch parsedCommand := Command(version, []string{"edit", id.String(), "--vault", vaultName}).(type) {
    case command.Edit:
      if parsedCommand.Id != id {
        t.Fatalf("Expected id to be '%v', but was '%v'", id, parsedCommand.Id)
      }
      if parsedCommand.VaultName != vaultName {
        t.Fatalf("Expected VaultName to be '%v' but was: '%v'", vaultName, parsedCommand.VaultName)
      }
      if parsedCommand.VaultPath != "" {
        t.Fatalf("Expected VaultPath to be empty but was: '%v'", parsedCommand.VaultPath)
      }
    default:
      t.Fatalf("Got unexpected command: %T", parsedCommand)
  }
}

func TestExecute_Delete(t *testing.T) {
  id := uuid.New()

  switch parsedCommand := Command(version, []string{"delete", id.String()}).(type) {
    case command.Delete:
      if parsedCommand.Id != id {
        t.Fatalf("Expected id to be '%v', but was '%v'", id, parsedCommand.Id)
      }
      if parsedCommand.VaultName != "" {
        t.Fatalf("Expected VaultName to be empty but was: '%v'", parsedCommand.VaultName)
      }
      if parsedCommand.VaultPath != "" {
        t.Fatalf("Expected VaultPath to be empty but was: '%v'", parsedCommand.VaultPath)
      }
    default:
      t.Fatalf("Got unexpected command: %T", parsedCommand)
  }
}

func TestExecute_DeleteWithCustomVaultPath(t *testing.T) {
  id := uuid.New()
  vaultPath := "/foo/bar/baz"

  switch parsedCommand := Command(version, []string{"delete", id.String(), "--path", vaultPath}).(type) {
    case command.Delete:
      if parsedCommand.Id != id {
        t.Fatalf("Expected id to be '%v', but was '%v'", id, parsedCommand.Id)
      }
      if parsedCommand.VaultName != "" {
        t.Fatalf("Expected VaultName to be empty but was: '%v'", parsedCommand.VaultName)
      }
      if parsedCommand.VaultPath != vaultPath {
        t.Fatalf("Expected VaultPath to be '%v' but was: '%v'", vaultPath, parsedCommand.VaultPath)
      }
    default:
      t.Fatalf("Got unexpected command: %T", parsedCommand)
  }
}

func TestExecute_DeleteWithVaultName(t *testing.T) {
  id := uuid.New()
  vaultName := "foo-bar"

  switch parsedCommand := Command(version, []string{"delete", id.String(), "--vault", vaultName}).(type) {
    case command.Delete:
      if parsedCommand.Id != id {
        t.Fatalf("Expected id to be '%v', but was '%v'", id, parsedCommand.Id)
      }
      if parsedCommand.VaultName != vaultName {
        t.Fatalf("Expected VaultName to be '%v' but was: '%v'", vaultName, parsedCommand.VaultName)
      }
      if parsedCommand.VaultPath != "" {
        t.Fatalf("Expected VaultPath to be empty but was: '%v'", parsedCommand.VaultPath)
      }
    default:
      t.Fatalf("Got unexpected command: %T", parsedCommand)
  }
}

func TestExecute_UserPasswordChange(t *testing.T) {
  switch parsedCommand := Command(version, []string{"user-password-change", "alice", "--users-dir", "/tmp/users"}).(type) {
    case command.UserPasswordChange:
      if parsedCommand.Username != "alice" || parsedCommand.UsersDirectory != "/tmp/users" {
        t.Fatalf("Expected user password change command, got: %+v", parsedCommand)
      }
    default:
      t.Fatalf("Got unexpected command: %T", parsedCommand)
  }
}

func TestExecute_Initialize(t *testing.T) {
  for _, args := range [][]string{{"--vault", "foo-bar"}, {"--path", "/foo/bar/baz"}} {
    parsedCommand, ok := Command(version, append(append([]string{"initialize"}, args...), "--users-dir", "/tmp/users")).(command.Initialize)
    if !ok || parsedCommand.UsersDirectory != "/tmp/users" {
      t.Fatalf("Unexpected initialize command: %+v", parsedCommand)
    }
    if args[0] == "--vault" && (parsedCommand.VaultName != args[1] || parsedCommand.VaultPath != "") {
      t.Fatalf("Unexpected named vault: %+v", parsedCommand)
    }
    if args[0] == "--path" && (parsedCommand.VaultPath != args[1] || parsedCommand.VaultName != "") {
      t.Fatalf("Unexpected explicit path: %+v", parsedCommand)
    }
  }
}

func TestExecute_UserCreate(t *testing.T) {
  parsedCommand, ok := Command(version, []string{"user-create", "bob"}).(command.UserCreate)
  if !ok || parsedCommand.Username != "bob" || parsedCommand.UsersDirectory != "" {
    t.Fatalf("Unexpected user-create command: %#v", parsedCommand)
  }

  parsedCommand, ok = Command(version, []string{"user-create", "bob", "--users-dir", "/var/lib/secrets/users"}).(command.UserCreate)
  if !ok || parsedCommand.Username != "bob" || parsedCommand.UsersDirectory != "/var/lib/secrets/users" {
    t.Fatalf("Unexpected user-create options: %#v", parsedCommand)
  }
}

func TestExecute_UserActivate(t *testing.T) {
  parsedCommand, ok := Command(version, []string{"user-activate", "bob"}).(command.UserActivate)
  if !ok || parsedCommand.Username != "bob" || parsedCommand.UsersDirectory != "" {
    t.Fatalf("Unexpected user-activate command: %#v", parsedCommand)
  }

  parsedCommand, ok = Command(version, []string{"user-activate", "bob", "--users-dir", "/var/lib/secrets/users"}).(command.UserActivate)
  if !ok || parsedCommand.Username != "bob" || parsedCommand.UsersDirectory != "/var/lib/secrets/users" {
    t.Fatalf("Unexpected user-activate options: %#v", parsedCommand)
  }
}

func TestExecute_UserAdd(t *testing.T) {
  parsedCommand, ok := Command(version, []string{"user-add", "bob"}).(command.UserAdd)
  if !ok || parsedCommand.Username != "bob" || parsedCommand.VaultName != "" || parsedCommand.VaultPath != "" || parsedCommand.UsersDirectory != "" {
    t.Fatalf("Unexpected user-add command: %#v", parsedCommand)
  }

  parsedCommand, ok = Command(version, []string{"user-add", "bob", "--vault", "production", "--users-dir", "/private/users"}).(command.UserAdd)
  if !ok || parsedCommand.Username != "bob" || parsedCommand.VaultName != "production" || parsedCommand.VaultPath != "" || parsedCommand.UsersDirectory != "/private/users" {
    t.Fatalf("Unexpected user-add options: %#v", parsedCommand)
  }

  parsedCommand, ok = Command(version, []string{"user-add", "bob", "--path", "/private/vault.json"}).(command.UserAdd)
  if !ok || parsedCommand.VaultPath != "/private/vault.json" || parsedCommand.VaultName != "" {
    t.Fatalf("Unexpected user-add vault path: %#v", parsedCommand)
  }
}

func TestExecute_UserListAndRemove(t *testing.T) {
  list := Command(version, []string{"user-list", "--vault", "production", "--users-dir", "/tmp/users"})
  listed, ok := list.(command.UserList)
  if !ok || listed.VaultName != "production" || listed.UsersDirectory != "/tmp/users" {
    t.Fatalf("Unexpected user-list command: %+v", list)
  }
  remove := Command(version, []string{"user-remove", "bob", "--path", "/tmp/vault", "--users-dir", "/tmp/users"})
  removed, ok := remove.(command.UserRemove)
  if !ok || removed.Username != "bob" || removed.VaultPath != "/tmp/vault" || removed.UsersDirectory != "/tmp/users" {
    t.Fatalf("Unexpected user-remove command: %+v", remove)
  }
}

func TestParseUsersDirectoryForVaultCommands(t *testing.T) {
	for _, args := range [][]string{
		{"list", "--vault=production", "--users-dir=/tmp/users"},
		{"add", "example", "--users-dir=/tmp/users"},
		{"edit", uuid.New().String(), "--users-dir=/tmp/users"},
		{"delete", uuid.New().String(), "--users-dir=/tmp/users"},
		{"user-add", "bob", "--users-dir=/tmp/users"},
		{"user-list", "--users-dir=/tmp/users"},
		{"user-remove", "bob", "--users-dir=/tmp/users"},
	} {
		parsed := Command(version, args)
		var usersDirectory string
		switch cmd := parsed.(type) {
		case command.List:
			usersDirectory = cmd.UsersDirectory
		case command.Add:
			usersDirectory = cmd.UsersDirectory
		case command.Edit:
			usersDirectory = cmd.UsersDirectory
		case command.Delete:
			usersDirectory = cmd.UsersDirectory
		case command.UserAdd:
			usersDirectory = cmd.UsersDirectory
		case command.UserList:
			usersDirectory = cmd.UsersDirectory
		case command.UserRemove:
			usersDirectory = cmd.UsersDirectory
		default:
			t.Fatalf("Unexpected command type %T for %v", parsed, args)
		}
		if usersDirectory != "/tmp/users" {
			t.Fatalf("Invalid users directory for %v: %q", args, usersDirectory)
		}
	}
}

func TestExecute_UserDestroy(t *testing.T) {
  switch parsedCommand := Command(version, []string{"user-destroy", "bob"}).(type) {
  case command.UserDestroy:
    if parsedCommand.Username != "bob" {
      t.Fatalf("Unexpected user-destroy arguments: %+v", parsedCommand)
    }
  default:
    t.Fatalf("Got unexpected command: %T", parsedCommand)
  }
}

func TestRawOutputOptionAndMalformedID(t *testing.T) {
 if cmd := Command(version, []string{"list", "--raw"}).(command.List); !cmd.Raw { t.Fatal("Raw option ignored") }
 parser := &docopt.Parser{HelpHandler: docopt.PrintHelpOnly}
 for _, name := range []string{"edit", "delete"} {
  for _, id := range []string{"bad-id", "zb57a54a-c70b-4a81-87db-7839d16f0176"} {
   if _, err := parseArguments(parser, version, []string{name, id}); err == nil { t.Fatalf("%s accepted invalid UUID %q", name, id) }
  }
  id := uuid.New()
  cmd := Command(version, []string{name, id.String()})
  switch c := cmd.(type) {
  case command.Edit:
   if c.Id != id { t.Fatal("Edit lost ID") }
  case command.Delete:
   if c.Id != id { t.Fatal("Delete lost ID") }
  default:
   t.Fatalf("Unexpected command %T", cmd)
  }
 }
}


func TestRemoveUnknownOption(t *testing.T) {
	for _, tc := range []struct {
		args     []string
		username string
	}{
		{[]string{"user-remove", "bob", "--remove-unknown", "--vault", "production"}, "bob"},
		{[]string{"user-remove", "--remove-unknown", "--vault", "production"}, ""},
	} {
		parsed, ok := Command(version, tc.args).(command.UserRemove)
		if !ok || !parsed.RemoveUnknown || parsed.Username != tc.username || parsed.VaultName != "production" {
			t.Fatalf("Unexpected recovery command: %#v", parsed)
		}
	}
	parser := &docopt.Parser{HelpHandler: docopt.PrintHelpOnly}
	for _, args := range [][]string{{"user-remove"}, {"user-list", "--remove-unknown"}, {"user-destroy", "bob", "--remove-unknown"}} {
		if _, err := parseArguments(parser, version, args); err == nil {
			t.Fatalf("Accepted invalid recovery arguments: %v", args)
		}
	}
}
