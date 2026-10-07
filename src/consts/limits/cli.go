package limits

const (
	// PORT_MIN: `-p PORT` lower bound
	PORT_MIN = 1

	// PORT_MAX: `-p PORT` upper bound
	PORT_MAX = 65535

	// PORT_DEFAULT: `-p PORT` default
	PORT_DEFAULT = 53

	// TIMEOUT_MIN: `-w TIMEOUT` lower bound
	TIMEOUT_MIN = 1

	// TIMEOUT_MAX: `-w TIMEOUT` upper bound
	TIMEOUT_MAX = 3600

	// TIMEOUT_DEFAULT: `-w TIMEOUT` default
	TIMEOUT_DEFAULT = 3
)
