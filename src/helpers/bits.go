package helpers

import (
	"encoding/binary"
	"xpruzir00/isa-proj/src/consts/limits"
)

/////////////////////////////////////////
///////////////// BITS //////////////////

// IsBitSet: Returns true if `b` bit at `indexFromEnd` is 1
func IsBitSet(b byte, indexFromEnd int) bool {
	return b>>indexFromEnd&1 == 1
}

// Uint16At: Returns 2 octets of `b` starting at `index` (big endian)
func Uint16At(b []byte, index int) uint16 {
	return binary.BigEndian.Uint16(b[index : index+2])
}

// IsQdCount: Whether QDCOUNT from `message`'s header is 1
func IsQdCount(message []byte) bool {
	return Uint16At(message, 4) == 1
}

// GetOpcode: Returns OPCODE bits of `b`
func GetOpcode(b byte) int {
	return int((b >> 3) & limits.OPCODE_MASK)
}

// GetRcode: Returns RCODE bits of `b`
func GetRcode(b byte) int {
	return int(b & limits.RCODE_MASK)
}

func GetQrcode(b byte) bool {
	return IsBitSet(b, 7)
}

// BytesArrayOfLength: returns List<Byte> of size `n`
func BytesArrayOfLength(n int) []byte {
	return make([]byte, n)
}
