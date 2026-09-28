package exit

const (
	// AllGood: success
	AllGood = 0

	// Usage: wrong args
	Usage = 64

	// Unavailable: socket cannot be bound
	Unavailable = 69

	// Config: any error from format sections of `zone files` and `blocklists`
	Config = 78

	// Internal: internal error
	Internal = 808
)
