package input

import (
  "os"
  "testing"
)

func withStdin(t *testing.T, value string) {
  t.Helper()
  file, err := os.CreateTemp(t.TempDir(), "stdin")
  if err != nil {
    t.Fatal(err)
  }
  t.Cleanup(func() { file.Close() })
  if _, err := file.WriteString(value); err != nil {
    t.Fatal(err)
  }
  if _, err := file.Seek(0, 0); err != nil {
    t.Fatal(err)
  }
  old := os.Stdin
  os.Stdin = file
  t.Cleanup(func() { os.Stdin = old })
}

func TestAskUsername(t *testing.T) {
  withStdin(t, " alice \n")
  username, err := AskUsername("Enter username: ")
  if err != nil || username != "alice" {
    t.Fatalf("Unexpected username: %q, %v", username, err)
  }
}

func TestAskCredentialsRejectsEmptyUsernameBeforePassword(t *testing.T) {
  for _, value := range []string{"", "\n", "  \n"} {
    t.Run(value, func(t *testing.T) {
      withStdin(t, value)
      username, password, err := AskCredentials()
      if err == nil || username != "" || password != nil {
        t.Fatal("Empty username accepted")
      }
    })
  }
}
