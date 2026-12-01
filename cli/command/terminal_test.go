package command

import "testing"

func TestTerminalOutput(t *testing.T) {
	value := "hello\n\tworld\x1b[2J\x1b]52;c;test\x07\r\x7f\u009b\xffä"
	want := "hello\n\tworld\\x1b[2J\\x1b]52;c;test\\x07\\x0d\\x7f\\u009b\\xffä"
	if got := terminalOutput(value, false, true); got != want {
		t.Fatalf("Got %q, want %q", got, want)
	}
	if got := terminalOutput(value, true, true); got != value {
		t.Fatal("Raw output changed")
	}
	if got := terminalOutput(value, false, false); got != value {
		t.Fatal("Piped output changed")
	}
}
