package limits

const (
	// MinMessageOctets: shorter than this is `dropped`
	MinMessageOctets = 12

	// MaxNameOctets: name longer than this does not parse
	MaxNameOctets = 255

	// MaxLabelOctets: label length octet 64..191 does not parse
	MaxLabelOctets = 63
)
