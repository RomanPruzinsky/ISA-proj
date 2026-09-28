package verdict

// Verdict: how it went
type Verdict string

const (
	// LOCAL: the name belongs to a loaded zone; answered from the zone
	LOCAL Verdict = "local"

	// BLOCKED: the name matches a blocklist entry
	BLOCKED Verdict = "blocked"

	// FORWARDED: the query was (or would have been) sent to the upstream
	FORWARDED Verdict = "forwarded"

	// INVALID: rejected in steps 3–8 of Message processing
	INVALID Verdict = "invalid"

	// DROPPED: no response sent (steps 1–2 of Message processing)
	DROPPED Verdict = "dropped"
)
