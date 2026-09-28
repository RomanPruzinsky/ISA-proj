package verdict

// Verdict: how it went
type Verdict string

const (
	// Local: the name belongs to a loaded zone; answered from the zone
	Local Verdict = "local"

	// Blocked: the name matches a blocklist entry
	Blocked Verdict = "blocked"

	// Forwarded: the query was (or would have been) sent to the upstream
	Forwarded Verdict = "forwarded"

	// Invalid: rejected in steps 3–8 of Message processing
	Invalid Verdict = "invalid"

	// Dropped: no response sent (steps 1–2 of Message processing)
	Dropped Verdict = "dropped"
)
