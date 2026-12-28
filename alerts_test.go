package main

import (
	"testing"
	"time"

	"github.com/caseymrm/whyawake/internal/pmset"
)

func TestAlertTracker(t *testing.T) {
	start := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	const own = 99
	stuck := pmset.Assertion{PID: 10, ID: 1, Started: start}
	sameProcess := pmset.Assertion{PID: 10, ID: 2, Started: start.Add(time.Minute)}
	other := pmset.Assertion{PID: 20, ID: 3, Started: start.Add(30 * time.Minute)}
	ours := pmset.Assertion{PID: own, ID: 4, Started: start}
	undated := pmset.Assertion{PID: 30, ID: 5}
	restarted := pmset.Assertion{PID: 10, ID: 6, Started: start.Add(2 * time.Hour)}
	all := []pmset.Assertion{undated, stuck, ours, sameProcess, other}

	var tracker alertTracker
	steps := []struct {
		name     string
		minute   int
		blockers []pmset.Assertion
		want     []uint64
	}{
		{"just under the threshold", 59, all, nil},
		{"one alert per process", 60, all, []uint64{1}},
		{"no repeat", 61, all, nil},
		{"second process crosses", 90, all, []uint64{3}},
		{"oldest released, process still over", 100, []pmset.Assertion{sameProcess, other}, nil},
		{"all released", 110, nil, nil},
		{"new block is young", 121, []pmset.Assertion{restarted}, nil},
		{"new block alerts again", 180, []pmset.Assertion{restarted}, []uint64{6}},
	}
	for _, s := range steps {
		got := tracker.check(s.blockers, start.Add(time.Duration(s.minute)*time.Minute), time.Hour, own)
		ok := len(got) == len(s.want)
		for i := 0; ok && i < len(got); i++ {
			ok = got[i].ID == s.want[i]
		}
		if !ok {
			t.Errorf("%s: got %+v, want IDs %v", s.name, got, s.want)
		}
	}
}

func TestNormalizeAlertMinutes(t *testing.T) {
	for stored, want := range map[int]int{0: 60, -1: alertOff, -7: alertOff, 1: 1, 240: 240} {
		if got := normalizeAlertMinutes(stored); got != want {
			t.Errorf("normalizeAlertMinutes(%d) = %d, want %d", stored, got, want)
		}
	}
}

func TestFormatAge(t *testing.T) {
	for d, want := range map[time.Duration]string{
		30 * time.Second:              "less than a minute",
		45 * time.Minute:              "45 min",
		2 * time.Hour:                 "2 h",
		5*time.Hour + 13*time.Minute:  "5 h 13 min",
		28*time.Hour + 59*time.Second: "28 h",
	} {
		if got := formatAge(d); got != want {
			t.Errorf("formatAge(%v) = %q, want %q", d, got, want)
		}
	}
}

func TestCleanText(t *testing.T) {
	for in, want := range map[string]string{
		"plain":                  "plain",
		"two\nlines\x1b[31m\tup": "two lines [31m up",
		"\u202egnp.exe":          "gnp.exe",
		"ééééé":                  "ééééé",
		"abcdefghijk":            "abcdefghi…",
	} {
		max := 10
		if in == "two\nlines\x1b[31m\tup" {
			max = 40
		}
		if got := cleanText(in, max); got != want {
			t.Errorf("cleanText(%q) = %q, want %q", in, got, want)
		}
	}
}
