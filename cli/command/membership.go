package command

import (
	"fmt"
	"io"

	"github.com/jarmo/secrets/storage"
)

func printMembershipWarnings(output io.Writer, report storage.MembershipReport) {
	for _, issue := range report.SkippedAccounts {
		// Filenames and parse errors are untrusted; quote the filename and avoid
		// printing arbitrary file contents or embedded terminal control sequences.
		fmt.Fprintf(output, "Warning: skipped invalid or unavailable account record %+q\n", issue.Filename)
	}
}
