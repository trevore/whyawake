package main

import (
	"fmt"
	"log"
	"sync/atomic"
	"time"

	"github.com/caseymrm/menuet/v2"
	"github.com/caseymrm/whyawake/internal/pmset"
	"github.com/caseymrm/whyawake/internal/proc"
)

const (
	// Persisted as an NSUserDefaults integer, in minutes. 0 is what a missing
	// key reads as, so it means the default and "off" needs its own value.
	// Any other positive number set with "defaults write" works too.
	alertDefaultsKey    = "alertMinutes"
	alertOff            = -1
	defaultAlertMinutes = 60

	alertCheckInterval = time.Minute
)

var alertChoices = []struct {
	label   string
	minutes int
}{
	{"Never", alertOff},
	{"30 minutes", 30},
	{"1 hour", 60},
	{"2 hours", 120},
	{"4 hours", 240},
}

// alertMinutes returns the configured threshold, or alertOff.
func alertMinutes() int {
	return normalizeAlertMinutes(menuet.Defaults().Integer(alertDefaultsKey))
}

func normalizeAlertMinutes(stored int) int {
	switch {
	case stored == 0:
		return defaultAlertMinutes
	case stored < 0:
		return alertOff
	}
	return stored
}

// alertTracker remembers which processes were already reported, so that each
// long block causes one notification.
type alertTracker struct {
	alerted map[int]bool // by PID
}

// check returns the blockers to report now: at most one per process, the
// oldest. blockers must be sorted oldest first. A process is forgotten, and
// can be reported again, once it no longer blocks for longer than threshold.
func (t *alertTracker) check(blockers []pmset.Assertion, now time.Time, threshold time.Duration, ownPID int) []pmset.Assertion {
	over := make(map[int]bool)
	var report []pmset.Assertion
	for _, b := range blockers {
		if b.PID == ownPID || over[b.PID] || b.Started.IsZero() || now.Sub(b.Started) < threshold {
			continue
		}
		over[b.PID] = true
		if !t.alerted[b.PID] {
			report = append(report, b)
		}
	}
	t.alerted = over
	return report
}

// notificationsDenied is refreshed in the background because asking macOS can
// block, which the menu must not do.
var notificationsDenied atomic.Bool

func monitorLongBlocks() {
	var tracker alertTracker
	for range time.Tick(alertCheckInterval) {
		if adHoc != "yes" {
			notificationsDenied.Store(menuet.App().NotificationAuthorization() == "denied")
		}
		minutes := alertMinutes()
		if minutes == alertOff {
			tracker = alertTracker{}
			continue
		}
		now := time.Now()
		threshold := time.Duration(minutes) * time.Minute
		for _, b := range tracker.check(displayBlockers(), now, threshold, int(cafPID.Load())) {
			sendBlockAlert(b, now)
		}
	}
}

func sendBlockAlert(b pmset.Assertion, now time.Time) {
	process, _ := proc.Lookup(b.PID)
	name := processName(b, process)
	age := formatAge(now.Sub(b.Started))
	log.Printf("%s (PID %d) has blocked the screen saver for %s", name, b.PID, age)
	notify(fmt.Sprintf("blocker-%d", b.PID),
		fmt.Sprintf("%s is blocking the screen saver", name),
		fmt.Sprintf("It has kept the display awake for %s. Quit it if you are not using it.", age))
}

// formatAge renders a duration as "45 min" or "5 h 13 min".
func formatAge(d time.Duration) string {
	minutes := int(d.Minutes())
	if minutes < 1 {
		return "less than a minute"
	}
	if minutes < 60 {
		return fmt.Sprintf("%d min", minutes)
	}
	if minutes%60 == 0 {
		return fmt.Sprintf("%d h", minutes/60)
	}
	return fmt.Sprintf("%d h %d min", minutes/60, minutes%60)
}

func alertMenuItems() []menuet.MenuItem {
	current := alertMinutes()
	label := fmt.Sprintf("%d minutes", current)
	for _, c := range alertChoices {
		if c.minutes == current {
			label = c.label
		}
	}
	items := []menuet.MenuItem{menuet.Regular{
		Text:     "Notify me when blocked for: " + label,
		FontSize: 12,
		Children: func() []menuet.MenuItem {
			current := alertMinutes()
			choices := make([]menuet.MenuItem, len(alertChoices))
			for i, c := range alertChoices {
				choices[i] = menuet.Regular{
					Text:    c.label,
					State:   c.minutes == current,
					Clicked: func() { menuet.Defaults().SetInteger(alertDefaultsKey, c.minutes) },
				}
			}
			return choices
		},
	}}
	if current != alertOff && notificationsDenied.Load() {
		items = append(items, menuet.Regular{
			Text:     "⚠️ Notifications are off in System Settings",
			FontSize: 12,
		})
	}
	return items
}
