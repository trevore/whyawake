// Package proc identifies processes well enough to signal the right one.
package proc

/*
#include <errno.h>
#include <libproc.h>
#include <stdint.h>
#include <sys/sysctl.h>

// Works for every process, including those of other users.
static int wa_proc_start(int pid, int64_t *sec, int64_t *usec) {
	int               mib[4] = {CTL_KERN, KERN_PROC, KERN_PROC_PID, pid};
	struct kinfo_proc info;
	size_t            size = sizeof(info);
	if (sysctl(mib, 4, &info, &size, NULL, 0) != 0) {
		return errno;
	}
	if (size == 0) {
		return ESRCH;
	}
	*sec  = info.kp_proc.p_starttime.tv_sec;
	*usec = info.kp_proc.p_starttime.tv_usec;
	return 0;
}
*/
import "C"

import (
	"errors"
	"fmt"
	"syscall"
	"unsafe"
)

// ErrGone means the process exited, whether or not its PID was reused.
var ErrGone = errors.New("the process has already exited")

// Process is one particular run of a program. A PID alone is not enough,
// because macOS reuses PIDs; the start time tells two runs apart.
type Process struct {
	PID  int
	Path string // executable, "" if unknown

	startSec, startUsec int64
}

// Lookup identifies the process that has this PID now.
func Lookup(pid int) (Process, error) {
	// 0 and negative PIDs address whole process groups, and 1 is launchd.
	if pid <= 1 {
		return Process{}, fmt.Errorf("refusing PID %d", pid)
	}
	var sec, usec C.int64_t
	if errno := syscall.Errno(C.wa_proc_start(C.int(pid), &sec, &usec)); errno == syscall.ESRCH {
		return Process{}, ErrGone
	} else if errno != 0 {
		return Process{}, fmt.Errorf("looking up PID %d: %w", pid, errno)
	}
	p := Process{PID: pid, startSec: int64(sec), startUsec: int64(usec)}
	var path [C.PROC_PIDPATHINFO_MAXSIZE]C.char
	if n := C.proc_pidpath(C.int(pid), unsafe.Pointer(&path[0]), C.uint32_t(len(path))); n > 0 {
		p.Path = C.GoStringN(&path[0], n)
	}
	return p, nil
}

// Signal sends sig only if the PID still belongs to the same process.
func (p Process) Signal(sig syscall.Signal) error {
	now, err := Lookup(p.PID)
	if err != nil {
		return err
	}
	if now.startSec != p.startSec || now.startUsec != p.startUsec {
		return ErrGone
	}
	if err := syscall.Kill(p.PID, sig); err == syscall.ESRCH {
		return ErrGone
	} else if err != nil {
		return err
	}
	return nil
}
