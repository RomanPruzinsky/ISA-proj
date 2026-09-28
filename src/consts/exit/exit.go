package exit

const (
	// ALL_GOOD: success
	ALL_GOOD = 0

	// USAGE: wrong args
	USAGE = 64

	// UNAVAILABLE: socket cannot be bound
	UNAVAILABLE = 69

	// CONFIG: any error from format sections of `zone files` and `blocklists`
	CONFIG = 78

	// INTERNAL: internal error
	INTERNAL = 808
)
