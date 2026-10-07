package server

import (
	"xpruzir00/isa-proj/src/helpers"

	"github.com/miekg/dns"
)

// parsedMessage: Parsed message from client
type parsedMessage struct {
	raw    []byte
	id     uint16
	qr     bool
	opcode int
	rd     bool
	cd     bool

	hasQuestion bool
	question    dns.Question
	hasOpt      bool
	udpSize     uint16
}

// newParsedMessage: Returns parsed `message` header fields
func newParsedMessage(message []byte) parsedMessage {
	m2 := message[2]
	m3 := message[3]

	return parsedMessage{
		raw:    message,
		id:     helpers.Uint16At(message, 0),
		qr:     helpers.GetQrcode(m2),
		opcode: helpers.GetOpcode(m2),
		rd:     helpers.IsBitSet(m2, 0),
		cd:     helpers.IsBitSet(m3, 4),
	}
}
