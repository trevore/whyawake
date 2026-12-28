#include "pmset.h"

#include <CoreFoundation/CoreFoundation.h>
#include <IOKit/pwr_mgt/IOPMLib.h>
#include <dispatch/dispatch.h>
#include <notify.h>
#include <stdlib.h>
#include <string.h>

// Implemented in Go.
extern void goAssertionsChanged(void);

// Not in the public SDK headers, but exported by IOKit.
extern IOReturn IOPMAssertionNotify(char *name, int req_type);
#define WA_NOTIFY_REGISTER 1
#define WA_ANY_CHANGED "com.apple.system.powermanagement.assertions.anychange"

// copy_string always NUL-terminates dst. Strings that don't fit are cut at a
// character boundary. Values of the wrong type become the empty string.
static void copy_string(CFTypeRef value, char *dst, size_t size) {
	dst[0] = 0;
	if (value == NULL || CFGetTypeID(value) != CFStringGetTypeID()) {
		return;
	}
	CFStringRef str  = (CFStringRef)value;
	CFIndex     used = 0;
	CFStringGetBytes(str, CFRangeMake(0, CFStringGetLength(str)),
	                 kCFStringEncodingUTF8, '?', false, (UInt8 *)dst,
	                 (CFIndex)size - 1, &used);
	dst[used] = 0;
}

static void copy_number(CFTypeRef value, CFNumberType type, void *dst) {
	if (value != NULL && CFGetTypeID(value) == CFNumberGetTypeID()) {
		CFNumberGetValue((CFNumberRef)value, type, dst);
	}
}

int wa_copy_assertions(wa_assertion **out, int *count) {
	*out   = NULL;
	*count = 0;

	CFDictionaryRef by_pid = NULL;
	IOReturn        ret    = IOPMCopyAssertionsByProcess(&by_pid);
	if (ret != kIOReturnSuccess) {
		return ret;
	}
	if (by_pid == NULL) {
		return 0;
	}

	CFIndex       processes = CFDictionaryGetCount(by_pid);
	const void  **lists     = calloc((size_t)processes + 1, sizeof(void *));
	wa_assertion *result    = NULL;
	CFIndex       total     = 0;
	int           n         = 0;
	if (lists == NULL) {
		ret = kIOReturnNoMemory;
		goto done;
	}
	CFDictionaryGetKeysAndValues(by_pid, NULL, lists);
	for (CFIndex i = 0; i < processes; i++) {
		if (CFGetTypeID(lists[i]) == CFArrayGetTypeID()) {
			total += CFArrayGetCount(lists[i]);
		}
	}
	if (total == 0) {
		goto done;
	}
	result = calloc((size_t)total, sizeof(wa_assertion));
	if (result == NULL) {
		ret = kIOReturnNoMemory;
		goto done;
	}

	for (CFIndex i = 0; i < processes; i++) {
		if (CFGetTypeID(lists[i]) != CFArrayGetTypeID()) {
			continue;
		}
		for (CFIndex j = 0; j < CFArrayGetCount(lists[i]); j++) {
			CFDictionaryRef d = CFArrayGetValueAtIndex(lists[i], j);
			if (d == NULL || CFGetTypeID(d) != CFDictionaryGetTypeID()) {
				continue;
			}
			wa_assertion *a = &result[n++];
			copy_number(CFDictionaryGetValue(d, CFSTR("AssertPID")),
			            kCFNumberIntType, &a->pid);
			copy_number(CFDictionaryGetValue(d, kIOPMAssertionLevelKey),
			            kCFNumberIntType, &a->level);
			copy_number(CFDictionaryGetValue(d, CFSTR("GlobalUniqueID")),
			            kCFNumberSInt64Type, &a->id);
			copy_string(CFDictionaryGetValue(d, kIOPMAssertionTypeKey),
			            a->type, sizeof(a->type));
			copy_string(CFDictionaryGetValue(d, kIOPMAssertionNameKey),
			            a->name, sizeof(a->name));
			copy_string(CFDictionaryGetValue(d, CFSTR("Process Name")),
			            a->process, sizeof(a->process));
			CFTypeRef started = CFDictionaryGetValue(d, CFSTR("AssertStartWhen"));
			if (started != NULL && CFGetTypeID(started) == CFDateGetTypeID()) {
				a->started = CFDateGetAbsoluteTime(started) +
				             kCFAbsoluteTimeIntervalSince1970;
			}
		}
	}

done:
	free(lists);
	CFRelease(by_pid);
	*out   = result;
	*count = n;
	return ret;
}

int wa_subscribe(void) {
	int      token = 0;
	IOReturn ret   = IOPMAssertionNotify(WA_ANY_CHANGED, WA_NOTIFY_REGISTER);
	if (ret != kIOReturnSuccess) {
		return ret;
	}
	return (int)notify_register_dispatch(WA_ANY_CHANGED, &token,
	                                     dispatch_get_main_queue(), ^(int t) {
		(void)t;
		goAssertionsChanged();
	});
}
