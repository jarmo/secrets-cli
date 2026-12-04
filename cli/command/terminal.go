package command

import (
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"golang.org/x/term"
)

func displaySecret(value string, raw bool) string {
	return terminalOutput(value, raw, term.IsTerminal(int(os.Stdout.Fd())))
}

func terminalOutput(value string, raw, terminal bool) string {
	if raw || !terminal {
		return value
	}
	// Preserve CRLF line endings without allowing standalone carriage returns.
	value = strings.ReplaceAll(value, "\r\n", "\n")
	var out strings.Builder
	for len(value) > 0 {
		r, size := utf8.DecodeRuneInString(value)
		if r == utf8.RuneError && size == 1 {
			fmt.Fprintf(&out, "\\x%02x", value[0])
		} else if (r < 0x20 && r != '\n' && r != '\t') || (r >= 0x7f && r <= 0x9f) {
			if r < 0x80 {
				fmt.Fprintf(&out, "\\x%02x", r)
			} else {
				fmt.Fprintf(&out, "\\u%04x", r)
			}
		} else {
			out.WriteString(value[:size])
		}
		value = value[size:]
	}
	return out.String()
}
