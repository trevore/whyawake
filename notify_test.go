package main

import (
	"os/exec"
	"strings"
	"testing"
)

// Runs the real argument handling, but returns the text instead of showing it.
func TestNotifyTextIsNotCode(t *testing.T) {
	for _, text := range []string{
		`plain`,
		`-e`,
		`" & (do shell script "echo pwned") & "`,
		`back\slash "quote" 'single' $(id) ünï`,
	} {
		cmd := notifyCommand(text, text)
		args := append([]string(nil), cmd.Args[1:]...)
		args[1] = strings.Replace(args[1],
			"display notification (item 2 of argv) with title (item 1 of argv)",
			`return (item 1 of argv) & "|" & (item 2 of argv)`, 1)
		out, err := exec.Command(cmd.Path, args...).CombinedOutput()
		if err != nil {
			t.Fatalf("%q: %v: %s", text, err, out)
		}
		if got, want := strings.TrimSuffix(string(out), "\n"), text+"|"+text; got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
