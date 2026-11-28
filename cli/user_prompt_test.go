package cli

import (
  "github.com/docopt/docopt-go"
  "testing"
)

func TestCommandsRejectRemovedUserFlag(t *testing.T) {
  for _, args := range [][]string{{"list"}, {"add", "name"}, {"edit", "id"}, {"delete", "id"}, {"initialize", "--path", "vault.json", "--alias", "personal"}, {"user-add", "bob"}, {"user-list"}, {"user-remove", "bob"}, {"user-destroy", "bob"}} {
    parser := &docopt.Parser{HelpHandler: docopt.NoHelpHandler}
    if _, err := parseArguments(parser, version, args); err != nil {
      t.Errorf("Rejected command without --user: %v: %v", args, err)
    }
    for _, flag := range [][]string{{"--user", "alice"}, {"--user=alice"}} {
      withUser := append(append([]string{}, args...), flag...)
      if _, err := parseArguments(parser, version, withUser); err == nil {
        t.Errorf("Accepted removed flag: %v", withUser)
      }
    }
  }
}
