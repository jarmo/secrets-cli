package completion

import (
	"embed"
	"fmt"
	"io"
	"strings"

	"github.com/jarmo/secrets-cli/v10/storage/path"
	"github.com/jarmo/secrets/user"
)

//go:embed bash zsh
var scripts embed.FS

func Script(output io.Writer, shell string) error {
	if shell != "bash" && shell != "zsh" {
		return fmt.Errorf("Unsupported shell: %s", shell)
	}
	contents, err := scripts.ReadFile(shell)
	if err != nil {
		return err
	}
	_, err = output.Write(contents)
	return err
}

func Candidates(output io.Writer, kind, directory string) {
	var candidates []string
	if kind == "vaults" {
		candidates, _ = path.VaultNames()
	} else if kind == "users" || kind == "pending" {
		directory, err := path.UsersDirectory(directory)
		if err != nil {
			return
		}
		if kind == "pending" {
			candidates, _ = user.ListPending(directory)
		} else {
			candidates, _ = user.List(directory)
		}
	}
	for _, candidate := range candidates {
		if candidate != "" && !strings.ContainsAny(candidate, "\r\n") {
			fmt.Fprintln(output, candidate)
		}
	}
}
