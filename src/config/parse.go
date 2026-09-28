package config

import (
	"fmt"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"time"
	"xpruzir00/isa-proj/src/consts/limits"
)

type ArgsParsingResult int

const (
	ALL_GOOD ArgsParsingResult = iota
	HELP_CALLED
	ERROR
)

func Parse(args []string) (Config, ArgsParsingResult) {
	config := DefaultConfig()

	if slices.Contains(args, "-h") || slices.Contains(args, "--help") {
		fmt.Println("./isa-dnsproxy -u DOH_URL [-p PORT] [-a ADDRESS] [-z ZONEFILE]... [-b BLOCKLIST]... [-w TIMEOUT] [--insecure]")
		return config, HELP_CALLED
	}

	wasU := false
	wasP := false
	wasA := false
	wasW := false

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
				if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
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
				if err != nil || p < limits.PortMin || p > limits.PortMax {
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

				config.ZoneFiles = append(config.ZoneFiles, value)
			}
		case "-b":
			{
				value, succeeded := getArgValue(args, &i)
				if !succeeded {
					return config, ERROR
				}

				config.Blocklists = append(config.Blocklists, value)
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
				if err != nil || w < limits.TimeoutMin || w > limits.TimeoutMax {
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
