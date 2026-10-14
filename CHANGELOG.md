# CHANGELOG - ISA proj - xpruzir00

## Version 1: Init

- Go project setup
- Constants
- Logger
- Trie

## Version 2: Arguments parsing

- Arguments parsing
- Wrong arguments exit with usage error, unreadable files with `EX_CONFIG` 78

## Version 3: Blocklists and zones

- Parsing blocklists
- Parsing zonefiles
- Printing errors
- Integrated to main and args parsing

## Version 4: Sockets and shutdown

- UDP and TCP sockets binding
- `listening on <address>:<port>` per socket
- `SIGINT` and `SIGTERM` exiting

## Version 5: Listening and message processing

- Goroutine per UDP/TCP
- UDP responses leave from receiving socket
- Message checks: `dropped`, `FORMERR`, `NOTIMP`, `REFUSED`
- `OPT` searching

## Version 6: Routing and responses

- Routing to `local`, `blocked` or `forwarded`
- Local answers with `aa`, `ANY`, CNAME chains, negative answers with `SOA` in authority
- Blocked names answer `NXDOMAIN` for any type
- UDP truncation to `TC` header-only response, limit 512 or client size clamped to 512..1232

## Version 7: DoH forwarding

- RFC 8484 `POST` with `application/dns-message`, ID set to 0 upstream and restored in response
- `SERVFAIL` on: connection failure, non-2xx status, redirect, invalid body or timeout `-w`
- Certificate verification, skipped with `--insecure`

## Version 8: Tests

- Unit and integration tests for parsing, sockets, listener, processing, DoH and local answers
- Tests of build and exit codes

## Version 9: Documentation

- Wrote CHANGELOG and README

---

## Known limitations

- DoH uses only `POST`, no `GET`
- No caching, every forwarded query is one upstream request
- No cap on outstanding upstream requests, one goroutine per message
- Queries on one TCP connection are answered in order, slow forwarded query delays later ones on same connection
- Zone file parentheses are not supported, record of unparsable non-mandatory type is skipped with warning
- Local CNAME chain is followed at most 8 times
- Blocklist names must have labels of letters, digits, `-` and `_`, internationalized names need punycode
- After signal process exits after 1.5 s at latest, idle TCP connections are not waited for
