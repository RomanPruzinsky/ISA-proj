package verdict

// Verdict: how it went
type Verdict string

const (
	// LOCAL: name belongs to loaded zone; answered from zone
	LOCAL Verdict = "local"

	// BLOCKED: name matches blocklist entry
	BLOCKED Verdict = "blocked"

	// FORWARDED: query was (or would have been) sent to upstream
	FORWARDED Verdict = "forwarded"

	// INVALID: rejected in steps 3–8 of Message processing
	INVALID Verdict = "invalid"

	// DROPPED: no response sent (steps 1–2 of Message processing)
	DROPPED Verdict = "dropped"
)
