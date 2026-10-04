package types

// BytesArrayOfLength: returns List<Byte> of size `n`
func BytesArrayOfLength(n int) []byte {
	return make([]byte, n)
}
