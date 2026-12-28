#ifndef WHYAWAKE_PMSET_H
#define WHYAWAKE_PMSET_H

#include <stdint.h>

typedef struct {
	int      pid;
	int      level;
	uint64_t id;       // system-wide unique assertion ID, 0 if unknown
	double   started;  // seconds since the Unix epoch, 0 if unknown
	char     type[64];
	char     name[256];
	char     process[256];
} wa_assertion;

// wa_copy_assertions stores a malloc'd array in *out (NULL when empty) that
// the caller must free, and its length in *count. Returns 0 on success or an
// IOReturn error code.
int wa_copy_assertions(wa_assertion **out, int *count);

// wa_subscribe arranges for goAssertionsChanged to be called on the main
// dispatch queue whenever any assertion changes. Returns 0 on success.
int wa_subscribe(void);

#endif
