# README - ISA proj - xpruzir00

## Overview

Upon start, program parses arguments, zonefiles and blocklists.
Then, acting as server, it listens on set sockets (TCP/UDP, IPv4/IPv6, address + port) and acts as DNS proxy:

- names in **zones** are answered straight away
- **blocked** names are answered as `NXDOMAIN`
- forwarded names are sent to _DoH upstream_ and its response is **forwarded** back

## Environment

Developed and tested in `devShell` `go` from [dev-envs](https://git.fit.vutbr.cz/NESFIT/dev-envs), commit `9aff6a51c50002d880b189657f37eff14a880413`.

Same as evaluation (`dev-envs` is flake registry entry):

```shell
nix develop dev-envs#isa -c nix develop dev-envs#go -c make
nix develop dev-envs#isa -c nix develop dev-envs#go -c make test
```

Locally, use `make shell`, which runs

```shell
nix develop ../dev-envs#go
```

## Build and run

**Build**: `make`

**Run**: `./isa-dnsproxy -u DOH_URL [-p PORT] [-a ADDRESS] [-z ZONEFILE]... [-b BLOCKLIST]... [-w TIMEOUT] [--insecure]`

> Default port (53) needs root, for unprivileged runs use `-p` (for example `-p 5300`)

**Tests**: `make test`

Dependencies are downloaded by `go` from `go.mod` / `go.sum` (internet access required on first run)

## Implemented features && behavior

- Arguments with validation based on assignment [11], wrong arguments exit with `64`
- UDP and TCP on same port [4, 10], dual-stack without `-a`, specific address(es) `-a`
- Message verdicts `local`, `blocked` (`NXDOMAIN` for whole subtree [2]), `forwarded`, `invalid` [1, 10], `dropped` and logic behind every decision:
-  - Local answers from zones with `aa`, CNAME chains (max 8 [11]), `ANY` [10], negative answers with `SOA`
-  - Forwarding using DoH (RFC 8484 `POST` [6]), `SERVFAIL` on failure, timeout `-w`, certificate verification unless `--insecure`
- `OPT` echo, UDP limit 512 or client size clamped to 512..1232 [3], `TC` header-only response [10], query log on `stdout`
- Exit codes `0`, `64` (usage), `69` (bind), `78` (files), `808` (internal) [11]
- `SIGINT`/`SIGTERM` answer in-flight queries `SERVFAIL` and exit `0`

## Architecture and concurrency

### Packages

- `main`: starts everything, handles signals and exit codes
- `config` (`blocklist`, `zone`): arguments, blocklists and zone files
- `server`: sockets, listeners, message processing, local/blocked/forwarded answers, DoH
- `trie`: label trie for zones and blocklists
- `logger`: query log, `sync.Mutex` keeps lines from mixing
- `consts`, `helpers`: constants and small shared functions

### Concurrency

- reader goroutine per UDP socket (IPv4, IPv6) and one accept loop for TCP
- goroutine per UDP message and per TCP connection, queries on one connection are handled in order
- slow upstream blocks only its own goroutine, `local` and `blocked` are answered immediately
- configuration is read-only after start, so no locks are needed
- `sync.WaitGroup` counts in-flight goroutines

### Shutdown

- `SIGINT`/`SIGTERM` cancel `context`: forwards answer `SERVFAIL`, idle TCP connections stop waiting
- readers stop: UDP read deadline is set to now, TCP listener is closed
- `WaitGroup` waits for in-flight queries, then UDP sockets are closed and process exits `0`
- safety timer exits after 1.5s in case waiting takes too long

## Libraries used

| Library                                                  | Version   | License      | Responsibility                                                                                                                                     |
| :------------------------------------------------------- | :-------- | :----------- | :------------------------------------------------------------------------------------------------------------------------------------------------- |
| [github.com/miekg/dns](https://github.com/miekg/dns) [9] | v1.1.73   | BSD-3-Clause | Handles DNS wire format and zone-record syntax                                                                                                     |
| [golang.org/x/net](https://pkg.go.dev/golang.org/x/net)  | v0.57.0   | BSD-3-Clause | Wraps UDP sockets and exposes per-packet control messages, which carry the destination address of each datagram.                                   |
| [Go standard library](https://pkg.go.dev/std)            | Go 1.26.7 | BSD-3-Clause | `net` - UDP/TCP sockets, `net/http` - DoH `POST`, connection pool, timeout, `crypto/tls` + `crypto/x509` - TLS handshake, certificate verification |

## Important design decisions

### DNS messages: parsing, building and truncation

- processing order from assignment [11]: shorter than 12 octets or `QR` = 1 `dropped`, `OPCODE` `NOTIMP`, `QDCOUNT` or question or other sections `FORMERR`, `QCLASS` `NOTIMP`, `AXFR`/`IXFR` `REFUSED`, then routing zone - blocklist - upstream
- parsed by hand: header bits, question and skipping of other sections (to check lengths and find single `OPT` with its UDP size), `miekg/dns` only decodes names
- built by `miekg/dns` (`Msg.Pack`, `SetEdns0`), forwarded responses are relayed as raw bytes, only ID is replaced
- truncation [3, 10]: UDP response over limit (512, with `OPT` client size clamped to 512..1232) is replaced by header with `TC`, question and own `OPT`, TCP is never truncated

### Zones and blocklists

Both are stored in `trie` ([trie.go](src/trie/trie.go)). Domain name space is a tree and domain is its subtree [8], so name is split to labels and reversed (`ads.example.com` is path `com` - `example` - `ads`)

- zones: node of apex holds `Zone`, `GetLongest` returns deepest zone on path, so longest apex wins
- blocklists: node marks blocked name, `GetLongest` finds entry only on label boundary, so `ads.example.com` blocks `x.ads.example.com` but not `bads.example.com`
- lookup cost depends on number of labels, not on number of entries
- blocklist names inside loaded zone are skipped, so zone is never blocked

- records: `Zone` holds map owner to records, owner of skipped record still exists
- `CNAME` chain: followed max 8 hops, loop or target outside zones ends it with `NOERROR`, last name decides `RCODE`
- negative answers: `NOERROR` if name exists (also as ancestor), else `NXDOMAIN`, both with `SOA` in authority
- optional types: all parsable by `miekg/dns` are served, others skipped with warning
- zone file checks: one type at one owner must have same TTL [5], `CNAME` owner has no other records

### DoH upstream

- tested against `https://dns.google/dns-query` (also checked `https://cloudflare-dns.com/dns-query`)
- RFC 8484 [6] as used: `POST` with `Content-Type` and `Accept` `application/dns-message`, query sent with ID 0 and client ID restored in response
- verified with `curl --data-binary` of query with ID 0 to both resolvers: `HTTP/2 200`, `content-type: application/dns-message`, valid response with `QR` = 1 and ID 0, certificate chain verified
- timeout `-w` covers whole request, redirects are not followed, any failure gives `SERVFAIL`, certificate and hostname are verified unless `--insecure`

### Other decisions

- without `-a`: two UDP and two TCP sockets (IPv4, IPv6), any bind failure (also host without IPv6) exits `69`
- optional types from zone files (for example `TXT`) are served when `miekg/dns` can parse them
- HTTP proxy environment variables are ignored, upstream is always contacted directly
- type mnemonics (query log, zone files) come from own copy of IANA registry [7] in [ianaNames.go](src/consts/qtype/ianaNames.go), because `miekg/dns` misses some registered types
- file-level errors (unreadable file, zone without `SOA`, same apex twice) are reported with line `0`, for example `x.zone:0: zone has no SOA`
- identical records in zone file are kept and returned as many times as written
- not implemented `GET`, caching and cap of upstream requests, see Known limitations

## Tests

> Environment:
>
> - machine: Lenovo Yoga Slim 7 ProX 14IAH7, Intel Core i7-12700H (14 cores, 20 threads), 16 GB RAM
> - software: Debian 13 (Linux 6.12.111), DiG 9.20.26, Go 1.26.7 (both from `devShell` `isa` + `go`), `dev-envs` commit `9aff6a51c50002d880b189657f37eff14a880413`
> - topology: `dig` and proxy on same machine (loopback), upstream `https://dns.google/dns-query` over Internet (VPN active)

### Unit and integration tests

`make test` runs `go test -count=1 ./src/...`, currently 96 tests, all pass.

Tests were made with help of AI (see Use of AI), I specified what is tested. Every test file starts with AI mark, `TestAiTestsMarked` checks it

| File                                                              | Tests                                                                                                                                                                                   |
| :---------------------------------------------------------------- | :-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `src/ZT_main_test.go`                                             | built binary as black box: exit codes `64`, `69`, `78`, `SIGINT`/`SIGTERM`, `SIGPIPE`, start-up time, `listening on` lines, query log format, `SSL_CERT_FILE`, examples from assignment |
| `src/ZT_build_test.go`                                            | `make` builds executable, `make NixDevShellName`, `make zip` archive content, UTF-8 sources, AI mark in tests                                                                           |
| `src/config/ZT_parse_test.go`                                     | arguments: defaults, values, repeated or out of range options, bad files                                                                                                                |
| `src/config/zone/ZT_zone_test.go`                                 | zone files: owner forms, `$ORIGIN`/`$TTL`, nested zones, unsupported types, every format error                                                                                          |
| `src/config/blocklist/ZT_blocklist_test.go`                       | blocklists: hosts format, comments, names in zones skipped, errors                                                                                                                      |
| `src/trie/ZT_trie_test.go`                                        | longest match, overwrite, empty trie                                                                                                                                                    |
| `src/server/ZT_processMessage_test.go`                            | message processing steps 1 - 9 of assignment, one test each                                                                                                                             |
| `src/server/ZT_localResponse_test.go`                             | local answers: type, `ANY`, `CNAME` chain, negative answers, TTL, blocked names                                                                                                         |
| `src/server/ZT_buildResponses_test.go`, `ZT_udpLimitting_test.go` | response header, UDP limit and `TC` header-only response                                                                                                                                |
| `src/server/ZT_doh_test.go`                                       | forwarding to fake upstream (`httptest`): `POST` headers, unchanged query and response, ID, redirects, TLS verification, `HTTP/1.1`, parallel queries, one request per query            |
| `src/server/ZT_listener_test.go`                                  | UDP reply from receiving socket, consecutive TCP queries, idle and client close, slow upstream does not delay others, response times                                                    |
| `src/server/ZT_socketBinding_test.go`                             | UDP and TCP, dual-stack, `-a` family, taken ports, closing releases ports                                                                                                               |
| `src/consts/qtype`, `src/logger`                                  | type names, escaping of names in log                                                                                                                                                    |

Tests use fake upstreams on loopback (`httptest`), no real upstream on Internet is needed. Statement coverage of `go test -cover`: `server` 91.8 %, `config` 95.6 %, `config/zone`, `config/blocklist`, `trie`, `qtype` 100 %, `main` is tested as separate process, so `go` does not count it

### Manual tests with `dig`

Setup (zone `big.lan` has 40 `A` records, so its response is 1161 octets):

```shell
{ echo '$ORIGIN big.lan.'; echo '$TTL 60'; echo '@ IN SOA ns.big.lan. a.big.lan. 1 2 3 4 5'; for i in $(seq 1 40); do echo "many IN A 10.0.0.$i"; done; } > /tmp/big.zone
./isa-dnsproxy -u https://dns.google/dns-query -p 15353 -a 127.0.0.1 -z src/ZT_testExamples/home.lan.zone -z /tmp/big.zone -b src/ZT_testExamples/ads.txt
```

Each test is `dig @127.0.0.1 -p 15353 <query>`, "Verdict" is from query log on `stdout`

| Query                                 | Expected                     | Actual                                                    | Verdict             |
| :------------------------------------ | :--------------------------- | :-------------------------------------------------------- | :------------------ |
| `example.com A`                       | upstream answer              | `NOERROR`, 2 `A`, flags `qr rd ra ad`                     | `forwarded NOERROR` |
| `example.com AAAA +tcp`               | same over TCP                | `NOERROR`, 2 `AAAA`                                       | `forwarded NOERROR` |
| `ads.example.com A`                   | blocked                      | `NXDOMAIN`, no answer, no authority                       | `blocked NXDOMAIN`  |
| `x.ads.example.com A`                 | blocked (subtree)            | `NXDOMAIN`                                                | `blocked NXDOMAIN`  |
| `bads.example.com A`                  | not blocked (label boundary) | `NOERROR`, upstream `SOA` in authority                    | `forwarded NOERROR` |
| `router.home.lan A`                   | local, `aa`                  | `NOERROR`, `192.168.1.1`, flags `qr aa rd ra`             | `local NOERROR`     |
| `media.home.lan A`                    | `CNAME` chain                | `CNAME nas.home.lan.` and `A 192.168.1.20`                | `local NOERROR`     |
| `nope.home.lan A`                     | `NXDOMAIN` with zone `SOA`   | `NXDOMAIN`, `SOA home.lan.` in authority                  | `local NXDOMAIN`    |
| `router.home.lan MX`                  | name exists, no type         | `NOERROR`, no answer, `SOA` in authority                  | `local NOERROR`     |
| `many.big.lan A +bufsize=512 +ignore` | `TC`, header only            | flags `qr aa tc rd ra`, 0 answers, 41 octets (with `OPT`) | `local NOERROR`     |
| `many.big.lan A +noedns +ignore`      | `TC`, header only, no `OPT`  | flags `qr aa tc rd ra`, 0 answers, 30 octets              | `local NOERROR`     |
| `many.big.lan A +ignore`              | fits 1232, not truncated     | 40 answers, 1161 octets                                   | `local NOERROR`     |
| `many.big.lan A +tcp`                 | never truncated              | 40 answers, 1161 octets                                   | `local NOERROR`     |

`+ignore` stops `dig` from repeating truncated query over TCP, without it log shows second line for TCP retry

### `tcpdump` excerpt

Query `dig @127.0.0.1 -p 15353 example.com` (proxy with `-u https://dns.google/dns-query -a 127.0.0.1`), captured by `sudo tcpdump -i any -n 'port 15353 or port 443'`, unrelated port 443 traffic of other programs and TCP options removed:

```text
09:41:19.062181 lo   In  IP 127.0.0.1.43343 > 127.0.0.1.15353: UDP, length 52
09:41:19.088063 tun0 Out IP6 2001:67c:1220:a14::1007.35278 > 2001:4860:4860::8888.443: Flags [S], length 0
09:41:19.093709 tun0 In  IP6 2001:4860:4860::8888.443 > 2001:67c:1220:a14::1007.35278: Flags [S.], length 0
09:41:19.093788 tun0 Out IP6 2001:67c:1220:a14::1007.35278 > 2001:4860:4860::8888.443: Flags [.], length 0
09:41:19.095323 tun0 Out IP6 2001:67c:1220:a14::1007.35278 > 2001:4860:4860::8888.443: Flags [.], seq 1:1305, length 1304
09:41:19.095336 tun0 Out IP6 2001:67c:1220:a14::1007.35278 > 2001:4860:4860::8888.443: Flags [P.], seq 1305:1499, length 194
09:41:19.117620 tun0 In  IP6 2001:4860:4860::8888.443 > 2001:67c:1220:a14::1007.35278: Flags [.], seq 1:1209, length 1208
09:41:19.118479 tun0 In  IP6 2001:4860:4860::8888.443 > 2001:67c:1220:a14::1007.35278: Flags [P.], seq 3625:3989, length 364
09:41:19.145517 tun0 Out IP6 2001:67c:1220:a14::1007.35278 > 2001:4860:4860::8888.443: Flags [P.], seq 1499:1563, length 64
09:41:19.146420 tun0 Out IP6 2001:67c:1220:a14::1007.35278 > 2001:4860:4860::8888.443: Flags [P.], seq 1563:1830, length 267
09:41:19.170682 tun0 In  IP6 2001:4860:4860::8888.443 > 2001:67c:1220:a14::1007.35278: Flags [P.], seq 3989:4519, length 530
09:41:19.170996 lo   In  IP 127.0.0.1.15353 > 127.0.0.1.43343: UDP, length 72
```

- 1st line: plain DNS query from `dig` (52 octets)
- 2nd - 4th line: proxy opens TCP connection to port 443 of `dns.google` (`2001:4860:4860::8888`), three-way handshake `[S]`, `[S.]`, `[.]`
- 5th - 6th line: client side of TLS handshake (`ClientHello`), 7th - 8th line: server side (`ServerHello`, certificate chain, 3 of 4 packets shown)
- 9th line: client finishes handshake
- 10th line: encrypted HTTP request (`POST` with 52 octets of DNS query in body), 11th line: encrypted HTTP response
- last line: plain DNS response to `dig` (72 octets, same as `MSG SIZE rcvd: 72` in `dig`), whole exchange took 109 ms (`dig` showed 112 ms)
- upstream is contacted using `HTTP/1.1` over TLS (Go `http.Transport` with own `tls.Config` does not use `HTTP/2`)

## Known limitations

- DoH uses only `POST`, no `GET`
- No caching, every forwarded query is one upstream request
- No cap on outstanding upstream requests, one goroutine per message
- Queries on one TCP connection are answered in order, slow forwarded query delays later ones on same connection

## Use of AI

Anthropic Claude Code (Claude Sonnet 5) was used to generate supporting artifacts:

- `Makefile` - generated based on structure of author's own previous IPK project makefiles
- `README.md` skeleton (section headings) and this `Use of AI` section
- `.editorconfig` - based on author's other projects' `.editorconfig` files
- `CHANGELOG.md` template - based on structure of author's own previous IPK project changelogs
- `README.md` structure - based on structure of author's own previous IPK project readmes
- `.gitignore`
- `tests`
- [ianaNames.go](src/consts/qtype/ianaNames.go) - table of IANA RR TYPEs transcribed from registry [7] (2026-10-16), updated by Claude Opus 5.5 on 2026-10-26 (`DELEGPARAM`, `DELEG`), code using table is own
- few comments were written by AI because of tight time schedule
- **research and planning**
- **Go setup**
- **code review** - checking whole project against `MUST`s of assignment and guidelines

## References

1. BELLIS, R. and J. ABLEY. _In the DNS, QDCOUNT Is (Usually) One_. RFC 9619. [online]. Internet Engineering Task Force (IETF), July 2024. ISSN 2070-1721. Available at: https://www.rfc-editor.org/info/rfc9619. [cit. 2026-10-15].
2. BORTZMEYER, S. and S. HUQUE. _NXDOMAIN: There Really Is Nothing Underneath_. RFC 8020. [online]. Internet Engineering Task Force (IETF), November 2016. ISSN 2070-1721. Available at: https://www.rfc-editor.org/info/rfc8020. [cit. 2026-10-15].
3. DAMAS, J., M. GRAFF and P. VIXIE. _Extension Mechanisms for DNS (EDNS(0))_. RFC 6891. [online]. Internet Engineering Task Force (IETF), April 2013. ISSN 2070-1721. Available at: https://www.rfc-editor.org/info/rfc6891. [cit. 2026-10-15].
4. DICKINSON, J. et al. _DNS Transport over TCP - Implementation Requirements_. RFC 7766. [online]. Internet Engineering Task Force (IETF), March 2016. ISSN 2070-1721. Available at: https://www.rfc-editor.org/info/rfc7766. [cit. 2026-10-15].
5. ELZ, R. and R. BUSH. _Clarifications to the DNS Specification_. RFC 2181. [online]. Network Working Group, July 1997. Available at: https://www.rfc-editor.org/info/rfc2181. [cit. 2026-10-15].
6. HOFFMAN, P. and P. MCMANUS. _DNS Queries over HTTPS (DoH)_. RFC 8484. [online]. Internet Engineering Task Force (IETF), October 2018. ISSN 2070-1721. Available at: https://www.rfc-editor.org/info/rfc8484. [cit. 2026-10-15].
7. INTERNET ASSIGNED NUMBERS AUTHORITY (IANA). _Domain Name System (DNS) Parameters: Resource Record (RR) TYPEs_. [online]. Last updated 2026-10-16. Available at: https://www.iana.org/assignments/dns-parameters/dns-parameters.xhtml#dns-parameters-4. [cit. 2026-10-26].
8. MATOUŠEK, P. _Síťové služby a jejich architektura_. Brno: Nakladatelství Vysokého učení technického v Brně VUTIUM, 2014. 396 p. ISBN 978-80-214-3766-1.
9. MIEKG. _dns: DNS library in Go_. [online]. GitHub. Version v1.1.73. Available at: https://github.com/miekg/dns. [cit. 2026-10-15].
10.   MOCKAPETRIS, P. _Domain Names - Implementation and Specification_. RFC 1035. [online]. Network Working Group, November 1987. Available at: https://www.rfc-editor.org/info/rfc1035. [cit. 2026-10-15].
11.   NES@FIT. _ISA Project_. [online]. Faculty of Information Technology, Brno University of Technology. Available at: https://git.fit.vutbr.cz/NESFIT/ISA-Project. [cit. 2026-10-15].
