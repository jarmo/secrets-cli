package input

import (
  "os"
  "fmt"
  "strings"
  "bufio"
  "syscall"
  "golang.org/x/term"
)

func Ask(message string) string {
  fmt.Print(message)
  scanner := bufio.NewScanner(os.Stdin)
  scanner.Buffer(make([]byte, 4096), 4096)
  if !scanner.Scan() {
    if err := scanner.Err(); err != nil {
      panic(fmt.Errorf("Unable to read input: %w", err))
    }
    return ""
  }
  return scanner.Text()
}

func AskMultiline(message string) string {
  fmt.Print(message)
  var value []string
  scanner := bufio.NewScanner(os.Stdin)
  scanner.Buffer(make([]byte, 4096), 8<<20)
  for scanner.Scan() {
      value = append(value, scanner.Text())
  }

  if err := scanner.Err(); err != nil {
    panic(fmt.Errorf("Unable to read secret value: %w", err))
  }
  return replaceUnprintableCharacters(strings.Join(value, "\n"))
}

// AskUsername reads a visible username and rejects empty input before authentication.
func AskUsername(message string) (string, error) {
  username := strings.TrimSpace(Ask(message))
  if username == "" {
    return "", fmt.Errorf("A username is required")
  }
  return username, nil
}

func AskCredentials() (string, []byte, error) {
  username, err := AskUsername("Enter username: ")
  if err != nil {
    return "", nil, err
  }
  return username, AskPassword("Enter user password: "), nil
}

func AskPassword(message string) []byte {
  fmt.Print(message)
  password, err := term.ReadPassword(int(syscall.Stdin))
  if err != nil {
    panic(err)
  }
  fmt.Println()

  return password
}

func replaceUnprintableCharacters(s string) string {
  ctrlD, ctrlX, ctrlZ := "\x04", "\x18", "\x1A"

  return strings.Replace(
    strings.Replace(
      strings.Replace(s,
      ctrlD, "", -1),
      ctrlX, "", -1),
      ctrlZ, "", -1)
}
