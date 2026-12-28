// Package pmset lists the power assertions that keep a Mac awake.
//
// It replaces github.com/caseymrm/go-pmset, which could deadlock on a
// malformed assertion and returned maps that another goroutine might still be
// writing. Every call here returns its own copy of the data.
package pmset

/*
#cgo LDFLAGS: -framework IOKit -framework CoreFoundation
#include <stdlib.h>
#include "pmset.h"
*/
import "C"

import (
	"fmt"
	"math"
	"sort"
	"sync"
	"time"
	"unsafe"
)

// Assertion is one power assertion held by a process.
type Assertion struct {
	PID     int
	Process string // process name as recorded by powerd
	Type    string // e.g. "PreventUserIdleDisplaySleep"
	Name    string // free text chosen by the process: do not trust it
	ID      uint64 // unique system-wide
	Started time.Time
}

// BlocksDisplaySleep reports whether the assertion stops the display from
// sleeping, and therefore the screen saver from starting.
func (a Assertion) BlocksDisplaySleep() bool {
	return a.Type == "PreventUserIdleDisplaySleep" || a.Type == "NoDisplaySleepAssertion"
}

// Assertions returns the active assertions, oldest first.
func Assertions() ([]Assertion, error) {
	var out *C.wa_assertion
	var count C.int
	if ret := C.wa_copy_assertions(&out, &count); ret != 0 {
		return nil, fmt.Errorf("listing power assertions: IOReturn 0x%08x", uint32(ret))
	}
	defer C.free(unsafe.Pointer(out))

	assertions := make([]Assertion, 0, int(count))
	for _, a := range unsafe.Slice(out, int(count)) {
		if a.level == 0 {
			continue // created but switched off
		}
		assertion := Assertion{
			PID:     int(a.pid),
			Process: C.GoString(&a.process[0]),
			Type:    C.GoString(&a._type[0]),
			Name:    C.GoString(&a.name[0]),
			ID:      uint64(a.id),
		}
		if a.started > 0 {
			sec, frac := math.Modf(float64(a.started))
			assertion.Started = time.Unix(int64(sec), int64(frac*1e9))
		}
		assertions = append(assertions, assertion)
	}
	sort.SliceStable(assertions, func(i, j int) bool {
		return assertions[i].Started.Before(assertions[j].Started)
	})
	return assertions, nil
}

var (
	subscriberMu sync.Mutex
	subscriber   chan<- struct{}
)

// Subscribe signals channel whenever any assertion changes, once the main
// dispatch queue is running. Signals are dropped rather than queued when the
// channel is full, so give it a buffer of one. A second call replaces the
// first channel.
func Subscribe(channel chan<- struct{}) error {
	subscriberMu.Lock()
	first := subscriber == nil
	subscriber = channel
	subscriberMu.Unlock()
	if !first {
		return nil
	}
	if ret := C.wa_subscribe(); ret != 0 {
		return fmt.Errorf("subscribing to power assertions: error 0x%08x", uint32(ret))
	}
	return nil
}

func notifySubscriber() {
	subscriberMu.Lock()
	channel := subscriber
	subscriberMu.Unlock()
	select {
	case channel <- struct{}{}:
	default: // full or nil: never stall the main queue
	}
}
