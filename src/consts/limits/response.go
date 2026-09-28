package limits

const (
	// UdpNoEdnsOctets: UDP response limit without `OPT`
	UdpNoEdnsOctets = 512

	// EdnsMinPayload: floor for the client's advertised UDP payload size with `OPT`
	EdnsMinPayload = 512

	// EdnsMaxPayload: ceiling for the client's advertised UDP payload size with `OPT`
	EdnsMaxPayload = 1232
)
