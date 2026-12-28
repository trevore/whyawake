package proc

import (
	"errors"
	"os/exec"
	"syscall"
	"testing"
)

func startSleep(t *testing.T) *exec.Cmd {
	t.Helper()
	cmd := exec.Command("/bin/sleep", "20")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cmd.Process.Kill()
		cmd.Wait()
	})
	return cmd
}

func TestSignalSameProcess(t *testing.T) {
	cmd := startSleep(t)
	p, err := Lookup(cmd.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	if p.Path != "/bin/sleep" {
		t.Errorf("Path = %q", p.Path)
	}
	if err := p.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	cmd.Wait()
	if err := p.Signal(syscall.SIGTERM); !errors.Is(err, ErrGone) {
		t.Errorf("after exit: got %v, want ErrGone", err)
	}
}

func TestSignalRefusesReusedPID(t *testing.T) {
	cmd := startSleep(t)
	p, err := Lookup(cmd.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	stale := p
	stale.startSec -= 60 // same PID, but remembered from an earlier process
	if err := stale.Signal(syscall.SIGKILL); !errors.Is(err, ErrGone) {
		t.Errorf("got %v, want ErrGone", err)
	}
	if err := p.Signal(syscall.Signal(0)); err != nil {
		t.Errorf("the innocent process was hit: %v", err)
	}
}

func TestLookupRefusesSpecialPIDs(t *testing.T) {
	for _, pid := range []int{-1, 0, 1} {
		if _, err := Lookup(pid); err == nil {
			t.Errorf("Lookup(%d) succeeded", pid)
		}
	}
}
