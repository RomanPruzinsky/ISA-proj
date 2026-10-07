package limits

const (
	// UDP_NO_EDNS_OCTETS: UDP response limit without `OPT`
	UDP_NO_EDNS_OCTETS = 512

	// EDNS_MIN_PAYLOAD: Floor for client's advertised UDP payload size with `OPT`
	EDNS_MIN_PAYLOAD = 512

	// EDNS_MAX_PAYLOAD: Ceiling for client's advertised UDP payload size with `OPT`
	EDNS_MAX_PAYLOAD = 1232
)
