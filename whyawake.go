package main

import (
	"errors"
	"fmt"
	"log"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unicode"

	"github.com/caseymrm/go-clamshell"
	"github.com/caseymrm/menuet/v2"
	"github.com/caseymrm/whyawake/internal/pmset"
	"github.com/caseymrm/whyawake/internal/proc"
)

// version is set by the Makefile. It stays empty in plain "go build" builds,
// which turns the update check off.
var version string

// updateRepo is the only place updates are fetched from.
const updateRepo = "trevore/whyawake"

// displayBlockers returns the assertions that keep the display awake, oldest
// first, including our own caffeinate process.
func displayBlockers() []pmset.Assertion {
	assertions, err := pmset.Assertions()
	if err != nil {
		log.Print(err)
		return nil
	}
	blockers := assertions[:0]
	for _, a := range assertions {
		if a.BlocksDisplaySleep() {
			blockers = append(blockers, a)
		}
	}
	return blockers
}

// cleanText makes text chosen by another process safe to show on one line.
func cleanText(s string, max int) string {
	s = strings.Join(strings.FieldsFunc(s, func(r rune) bool {
		return unicode.IsSpace(r) || !unicode.IsPrint(r)
	}), " ")
	if r := []rune(s); len(r) > max {
		s = string(r[:max-1]) + "…"
	}
	return s
}

// processName prefers the executable's real name over the one powerd recorded.
func processName(a pmset.Assertion, p proc.Process) string {
	name := a.Process
	if p.Path != "" {
		name = filepath.Base(p.Path)
	}
	if name = cleanText(name, 40); name == "" {
		name = "Unknown process"
	}
	return name
}

func menuItems() []menuet.MenuItem {
	items := make([]menuet.MenuItem, 0)

	if preventingSleep() {
		items = append(items, menuet.Regular{
			Text:     preventionRemaining(),
			FontSize: 12,
		})
		items = append(items,
			menuet.Regular{
				Text:    "Deactivate",
				Clicked: cancelSleepPrevention,
			},
			menuet.Separator{},
		)
	}

	processes := make([]menuet.MenuItem, 0)
	for _, blocker := range displayBlockers() {
		if blocker.PID == int(cafPID.Load()) {
			continue
		}
		processes = append(processes, blockerItem(blocker))
	}
	if len(processes) > 0 {
		text := "1 process keeping your Mac awake"
		if len(processes) > 1 {
			text = fmt.Sprintf("%d processes keeping your Mac awake", len(processes))
		}
		items = append(items, menuet.Regular{
			Text:     text,
			FontSize: 12,
		})
		items = append(items, processes...)
	} else if !preventingSleep() {
		items = append(items, menuet.Regular{
			Text: "Your Mac can sleep",
		})
	}

	items = append(items, menuet.Separator{})
	items = append(items, menuet.Regular{
		Text:     "Keep this Mac awake",
		FontSize: 12,
	})
	items = append(items, sleepOptions()...)

	items = append(items, menuet.Separator{})
	items = append(items, menuet.Regular{
		Text:     leftClickDefaultLabel(),
		FontSize: 12,
		Children: leftClickDefaultMenu,
	})
	items = append(items, alertMenuItems()...)

	return items
}

func blockerItem(blocker pmset.Assertion) menuet.MenuItem {
	// Identify the process now, so that a click acts on the one shown here.
	process, err := proc.Lookup(blocker.PID)
	name := processName(blocker, process)
	item := menuet.Regular{Text: name}
	if reason := cleanText(blocker.Name, 60); reason != "" {
		item.Text = fmt.Sprintf("%s (%s)", name, reason)
	}
	if !blocker.Started.IsZero() {
		item.Text += ", " + formatAge(time.Since(blocker.Started))
	}
	if err == nil {
		item.Clicked = func() { killProcess(name, process) }
	}
	return item
}

func setMenuState() {
	image := "Red Eye.pdf"
	if len(displayBlockers()) == 0 {
		image = "Eye.pdf"
	}
	if preventingSleep() {
		image = "Awake Eye.pdf"
	}
	menuet.App().SetMenuState(&menuet.MenuState{
		Image: image,
	})
	menuet.App().MenuChanged()
}

func monitorAssertionChanges(channel <-chan struct{}) {
	for range channel {
		setMenuState()
	}
}

func monitorClamshell(channel chan bool) {
	for closed := range channel {
		if closed && preventingSleep() && cafMinutes == lidMode {
			cancelSleepPrevention()
		}
	}
}

func killProcess(name string, process proc.Process) {
	response := menuet.App().Alert(menuet.Alert{
		MessageText:     fmt.Sprintf("Kill %s?", name),
		InformativeText: fmt.Sprintf("PID %d\n%s", process.PID, cleanText(process.Path, 200)),
		Buttons:         []string{"Kill", "Force Kill", "Cancel"},
	})
	var sig syscall.Signal
	switch response.Button {
	case 0:
		sig = syscall.SIGTERM
	case 1:
		sig = syscall.SIGKILL
	default:
		return
	}
	log.Printf("Sending %v to %s (PID %d)", sig, name, process.PID)
	if err := process.Signal(sig); err != nil && !errors.Is(err, proc.ErrGone) {
		menuet.App().Alert(menuet.Alert{
			MessageText:     fmt.Sprintf("Could not kill %s", name),
			InformativeText: err.Error(),
			Buttons:         []string{"OK"},
		})
	}
}

func main() {
	assertionsChannel := make(chan struct{}, 1)
	if err := pmset.Subscribe(assertionsChannel); err != nil {
		log.Print(err)
	}
	go monitorAssertionChanges(assertionsChannel)
	clamshellChannel := make(chan bool, 4)
	clamshell.SubscribeClamshellChanges(clamshellChannel)
	go monitorClamshell(clamshellChannel)
	go monitorLongBlocks()
	setMenuState()
	app := menuet.App()
	app.Name = "Why Awake?"
	app.Label = "com.github.trevore.whyawake"
	app.Children = menuItems
	app.AutoUpdate.Version = version
	app.AutoUpdate.Repo = updateRepo
	refreshLeftClickHandler()
	app.RunApplication()
}
