package helpers

/////////////////////////////////////////
///////////////// BITS //////////////////

// IsBitSet: Returns true if `b` bit at `indexFromEnd` is 1
func IsBitSet(b byte, indexFromEnd int) bool {
	return b>>indexFromEnd&1 == 1
}
