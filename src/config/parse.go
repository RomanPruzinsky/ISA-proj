package config

import (
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"time"
	"xpruzir00/isa-proj/src/config/blocklist"
	"xpruzir00/isa-proj/src/config/zone"
	"xpruzir00/isa-proj/src/consts/limits"
	"xpruzir00/isa-proj/src/consts/print"
)

type ArgsParsingResult int

const (
	ALL_GOOD ArgsParsingResult = iota
	HELP_CALLED
	ERROR
	FILE_ERROR
)

func Parse(args []string) (Config, ArgsParsingResult) {
	config := DefaultConfig()

	if slices.Contains(args, "-h") || slices.Contains(args, "--help") {
		print.Out("./isa-dnsproxy -u DOH_URL [-p PORT] [-a ADDRESS] [-z ZONEFILE]... [-b BLOCKLIST]... [-w TIMEOUT] [--insecure]")
		return config, HELP_CALLED
	}

	wasU := false
	wasP := false
	wasA := false
	wasW := false

	var zonePaths []string
	var blocklistPaths []string

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "-u":
			{
				if wasU {
					return config, ERROR
				}
				value, succeeded := getArgValue(args, &i)
				if !succeeded {
					return config, ERROR
				}

				u, err := url.Parse(value)
				if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
					return config, ERROR
				}

				wasU = true
				config.Upstream = u
			}
		case "-p":
			{
				if wasP {
					return config, ERROR
				}
				value, succeeded := getArgValue(args, &i)
				if !succeeded {
					return config, ERROR
				}

				p, err := strconv.Atoi(value)
				if err != nil || p < limits.PORT_MIN || p > limits.PORT_MAX {
					return config, ERROR
				}

				wasP = true
				config.Port = uint16(p)
			}
		case "-a":
			{
				if wasA {
					return config, ERROR
				}
				value, succeeded := getArgValue(args, &i)
				if !succeeded {
					return config, ERROR
				}

				a, err := netip.ParseAddr(value)
				if err != nil || a.Zone() != "" {
					return config, ERROR
				}

				wasA = true
				config.Address = a
			}
		case "-z":
			{
				value, succeeded := getArgValue(args, &i)
				if !succeeded {
					return config, ERROR
				}

				zonePaths = append(zonePaths, value)
			}
		case "-b":
			{
				value, succeeded := getArgValue(args, &i)
				if !succeeded {
					return config, ERROR
				}

				blocklistPaths = append(blocklistPaths, value)
			}
		case "-w":
			{
				if wasW {
					return config, ERROR
				}
				value, succeeded := getArgValue(args, &i)
				if !succeeded {
					return config, ERROR
				}

				w, err := strconv.Atoi(value)
				if err != nil || w < limits.TIMEOUT_MIN || w > limits.TIMEOUT_MAX {
					return config, ERROR
				}

				wasW = true
				config.Timeout = time.Duration(w) * time.Second
			}
		case "--insecure":
			{
				config.Insecure = true
			}
		default:
			{
				return config, ERROR
			}
		}
	}

	if config.Upstream == nil {
		return config, ERROR
	}

	zones, err := zone.Load(zonePaths)
	if err != nil {
		print.Err("%s", err)
		return config, FILE_ERROR
	}
	config.Zones = zones

	blocked, err := blocklist.Load(blocklistPaths, zones)
	if err != nil {
		print.Err("%s", err)
		return config, FILE_ERROR
	}
	config.Blocklist = blocked

	return config, ALL_GOOD
}

// getArgValue: Increments i, checks borders, and if true, returns (value, true), else false
func getArgValue(args []string, i *int) (string, bool) {
	(*i)++
	if *i >= len(args) {
		return "", false
	}
	return args[*i], true
}
