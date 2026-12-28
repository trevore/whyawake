package pmset

import (
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"
)

func startBlocker(t *testing.T) int {
	t.Helper()
	cmd := exec.Command("/usr/bin/caffeinate", "-d", "-t", "20")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cmd.Process.Kill()
		cmd.Wait()
	})
	return cmd.Process.Pid
}

func find(t *testing.T, pid int) (Assertion, bool) {
	t.Helper()
	assertions, err := Assertions()
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range assertions {
		if a.PID == pid && a.BlocksDisplaySleep() {
			return a, true
		}
	}
	return Assertion{}, false
}

func TestAssertionsReportsBlocker(t *testing.T) {
	pid := startBlocker(t)
	deadline := time.Now().Add(5 * time.Second)
	for {
		a, ok := find(t, pid)
		if ok {
			if a.Process != "caffeinate" || !strings.Contains(a.Name, "caffeinate") || a.ID == 0 {
				t.Errorf("unexpected assertion: %+v", a)
			}
			if age := time.Since(a.Started); age < -time.Second || age > 10*time.Second {
				t.Errorf("implausible start time %v (age %v)", a.Started, age)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("caffeinate's assertion never appeared")
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// Run with -race: concurrent callers must not share state or block each other.
func TestAssertionsConcurrent(t *testing.T) {
	startBlocker(t)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 50 {
				if _, err := Assertions(); err != nil {
					t.Error(err)
					return
				}
			}
		})
	}
	wg.Wait()
}

func TestNotifySubscriberNeverBlocks(t *testing.T) {
	notifySubscriber() // no subscriber yet
	channel := make(chan struct{}, 1)
	subscriberMu.Lock()
	subscriber = channel
	subscriberMu.Unlock()
	t.Cleanup(func() { subscriber = nil })
	for range 3 {
		notifySubscriber()
	}
	if len(channel) != 1 {
		t.Errorf("got %d queued signals, want 1", len(channel))
	}
}
