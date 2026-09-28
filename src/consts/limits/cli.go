package limits

const (
	// PortMin: `-p PORT` lower bound
	PortMin = 1

	// PortMax: `-p PORT` upper bound
	PortMax = 65535

	// PortDefault: `-p PORT` default
	PortDefault = 53

	// TimeoutMin: `-w TIMEOUT` lower bound
	TimeoutMin = 1

	// TimeoutMax: `-w TIMEOUT` upper bound
	TimeoutMax = 3600

	// TimeoutDefault: `-w TIMEOUT` default
	TimeoutDefault = 3
)
