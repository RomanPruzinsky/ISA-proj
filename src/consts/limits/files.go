package limits

// BlockListEntryMaxLen: blocklist name longer than this, excluding trailing dot, is an error
const BlockListEntryMaxLen = 253

// TtlBase: numeric base of TTL in zone file
const TtlBase = 10

// TtlBits: bit size of TTL in zone file, 31 bits is 2147483647
const TtlBits = 31
