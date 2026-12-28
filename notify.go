package main

import (
	"log"
	"os/exec"

	"github.com/caseymrm/menuet/v2"
)

// adHoc is set to "yes" by the Makefile for ad hoc signed builds. macOS denies
// those the notification API outright, without asking the user, so they post
// through osascript instead. Notifications then appear under "Script Editor"
// in System Settings.
var adHoc string

// The text arrives as arguments. Never build it into the script: other
// processes choose part of it.
const notifyScript = `on run argv
	display notification (item 2 of argv) with title (item 1 of argv)
end run`

func notifyCommand(title, message string) *exec.Cmd {
	// "--" keeps text that starts with "-" from being read as an option.
	return exec.Command("/usr/bin/osascript", "-e", notifyScript, "--", title, message)
}

// notify shows a notification. A later one with the same id replaces the
// earlier one, except in ad hoc builds.
func notify(id, title, message string) {
	if adHoc != "yes" {
		menuet.App().Notification(menuet.Notification{
			Identifier: id,
			Title:      title,
			Message:    message,
		})
		return
	}
	if out, err := notifyCommand(title, message).CombinedOutput(); err != nil {
		log.Printf("Could not show a notification: %v: %s", err, out)
	}
}
