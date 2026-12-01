package command

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/jarmo/secrets/storage"
	"github.com/jarmo/secrets/user"
)

func TestMembershipWarningsEscapeFilenames(t *testing.T) {
	var output bytes.Buffer
	printMembershipWarnings(&output, storage.MembershipReport{SkippedAccounts: []user.DiscoveryIssue{{Filename: "bad\x1b[2J\n.json", Err: errors.New("untrusted error contents")}}})
	if strings.Contains(output.String(), "\x1b") || strings.Contains(output.String(), "untrusted error contents") || !strings.Contains(output.String(), `bad\x1b[2J\n.json`) {
		t.Fatalf("Unsafe warning: %q", output.String())
	}
}

func TestUnknownRemovalRequiresExactConfirmation(t *testing.T) {
	for _, answer := range []string{"", "no", "y", "YES", "yes ", " yes"} {
		if confirmUnknownRemoval(answer) {
			t.Fatalf("Accepted %q", answer)
		}
	}
	if !confirmUnknownRemoval("yes") {
		t.Fatal("Rejected confirmation")
	}
}
