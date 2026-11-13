package limits

const (
	// EDNS_MIN_PAYLOAD: Floor for client's advertised UDP payload size
	EDNS_MIN_PAYLOAD = 512

	// EDNS_MAX_PAYLOAD: Ceiling for client's advertised UDP payload size with `OPT`
	EDNS_MAX_PAYLOAD = 1232
)
