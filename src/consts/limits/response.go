package limits

const (
	// UdpNoEdnsOctets: UDP response limit without `OPT`
	UdpNoEdnsOctets = 512

	// EdnsMinPayload: Floor for client's advertised UDP payload size with `OPT`
	EdnsMinPayload = 512

	// EdnsMaxPayload: Ceiling for client's advertised UDP payload size with `OPT`
	EdnsMaxPayload = 1232
)
