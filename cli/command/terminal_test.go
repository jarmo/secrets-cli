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

func TestTerminalOutputLineEndings(t *testing.T) {
	for _, tc := range []struct {
		name, value, want string
	}{
		{"LF", "first\nsecond\n", "first\nsecond\n"},
		{"CRLF", "first\r\nsecond\r\n", "first\nsecond\n"},
		{"mixed", "first\nsecond\r\nthird", "first\nsecond\nthird"},
		{"standalone CR", "first\rsecond\r", "first\\x0dsecond\\x0d"},
		{"CR before CRLF", "first\r\r\nsecond", "first\\x0d\nsecond"},
		{"CRLF with controls", "first\r\n\x1b[2J\rsecond", "first\n\\x1b[2J\\x0dsecond"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := terminalOutput(tc.value, false, true); got != tc.want {
				t.Fatalf("Got %q, want %q", got, tc.want)
			}
			if got := terminalOutput(tc.value, true, true); got != tc.value {
				t.Fatalf("Raw output changed: got %q, want %q", got, tc.value)
			}
			if got := terminalOutput(tc.value, false, false); got != tc.value {
				t.Fatalf("Piped output changed: got %q, want %q", got, tc.value)
			}
		})
	}
}
