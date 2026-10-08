package limits

// BLOCK_LIST_ENTRY_MAX_LEN: blocklist name longer than this, excluding trailing dot, is error
const BLOCK_LIST_ENTRY_MAX_LEN = 253

// TTL_BASE: numeric base of TTL in zone file
const TTL_BASE = 10

// TTL_BITS: bit size of TTL in zone file, 31 bits is 2147483647
const TTL_BITS = 31

// SOA_COUNTER_BITS: bit size of `SOA` serial, refresh, retry and expire, 32 bits is 4294967295
const SOA_COUNTER_BITS = 32
