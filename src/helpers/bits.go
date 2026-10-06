package helpers

import "encoding/binary"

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

// GetOpcode: Returns OPCODE bits of `b`
func GetOpcode(b byte) int {
	return int(b>>3) & 0b0000_1111
}

func GetQrcode(b byte) bool {
	return IsBitSet(b, 7)
}

// BytesArrayOfLength: returns List<Byte> of size `n`
func BytesArrayOfLength(n int) []byte {
	return make([]byte, n)
}
