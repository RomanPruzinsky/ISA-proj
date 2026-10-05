package server

import (
	"xpruzir00/isa-proj/src/config"
	"xpruzir00/isa-proj/src/config/zone"
	"xpruzir00/isa-proj/src/consts/verdict"
	"xpruzir00/isa-proj/src/helpers"
)

// decideRouting: Decides which way to send packet pack(et)ing
func decideRouting(cfg config.Config, name string) (verdict.Verdict, *zone.Zone) {
	name = helpers.LowercasedLastdotless(name)

	if foundZone, found := cfg.Zones.GetLongest(name); found {
		return verdict.LOCAL, &foundZone
	}

	if _, found := cfg.Blocklist.GetLongest(name); found {
		return verdict.BLOCKED, nil
	}

	return verdict.FORWARDED, nil
}
