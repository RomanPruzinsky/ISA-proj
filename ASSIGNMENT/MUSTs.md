# MUSTs

Every `MUST` / `MUST NOT` requirement of ASSIGNMENT.md and ASSIGNMENT-GLOBAL.md in order of appearance, numbered per file. Meta mentions of `` `MUST` `` (interpretation rules, testing and evaluation notes) are skipped

# ASSIGNMENT.md

## 1 Use of AI in README

its use MUST be marked in the `Use of AI` section of your `README.md`

> not tested - README content

## 2 Follow guidelines and AI-USAGE

Students MUST follow the [guidelines](https://git.fit.vutbr.cz/NESFIT/Project-Guidelines) and [AI-USAGE.md](https://git.fit.vutbr.cz/NESFIT/Project-Guidelines/src/branch/main/AI-USAGE.md).

> not tested - process rule

## 3 Explain libraries at defence

At the defence you MUST be able to explain what every library you use does at the protocol level and why you chose it.

> not tested - oral defence

## 4 Own program, no DNS server wrapper

The executable MUST be your program, not a wrapper around an existing DNS server.

> not tested - design rule

## 5 Test helpers not imported

test helpers MUST NOT be imported by the program.

> src/ZT_main_test.go - TestTestHelpersNotImported

## 6 Accept UDP and TCP

The proxy MUST accept messages over UDP and TCP on the configured port.

> src/server/ZT_socketBinding_test.go - TestAcceptsUdpAndTcp

> src/server/ZT_listener_test.go - TestTcpConsecutiveQueries, TestUdpTruncatedTcpNot

## 7 Without -a serve IPv4 and IPv6

Without `-a` it MUST serve IPv4 and IPv6 (one dual-stack socket per transport or two sockets)

> src/server/ZT_socketBinding_test.go - TestDefaultIsDualStack

## 8 With -a bind only that address

with `-a` it MUST bind exactly that address and serve only its family (`0.0.0.0` IPv4 only, `::` IPv6 only).

> src/server/ZT_socketBinding_test.go - TestAddressServesOnlyItsFamily

## 9 Bind failure exits 69

If a socket cannot be bound, it MUST exit non-zero (`EX_UNAVAILABLE` 69).

> src/server/ZT_socketBinding_test.go - TestBindUdpTaken, TestBindUdp6TakenWithoutAddress, TestBindTcpTakenClosesUdp

> src/ZT_main_test.go - TestBindFailExitsUnavailable

## 10 UDP response from receiving socket

UDP responses MUST leave from the socket that received the query.

> src/server/ZT_listener_test.go - TestUdpResponseFromReceivingSocket

## 11 Consecutive TCP queries

The proxy MUST handle several consecutive queries per connection and SHOULD answer pipelined queries in any order (RFC 7766).

> src/server/ZT_listener_test.go - TestTcpConsecutiveQueries

## 12 TCP idle and client close

It MUST close a connection after 10 s of idleness (tolerance +5 s) or when the client closes it

> src/server/ZT_listener_test.go - TestTcpIdleClose, TestTcpClientClose

## 13 Slow upstream or client does not delay others

A slow upstream or client MUST NOT delay other messages on any transport or from any address.

> src/server/ZT_listener_test.go - TestSlowDoesNotDelay

## 14 Survive SIGPIPE and disconnects

The proxy MUST survive `SIGPIPE` and clients disconnecting at any moment.

> src/ZT_main_test.go - TestSurvivesSigpipeAndDisconnects

## 15 Message processing order

The proxy MUST check every message in this order; the first failing check decides:

> src/server/ZT_processMessage_test.go - TestStep1ShortMessage, TestStep2QrSet, TestStep3Opcode, TestStep4QdCount, TestStep5Question, TestStep6Sections, TestStep7Class, TestStep8Transfer, TestStep9Routing

## 16 Other records and flags are no errors

Records in the other sections of a query (such as the `OPT` every `dig` sends) and the flags `TC`, `AA`, `RA`, `AD`, `Z` MUST NOT be treated as errors; the `OPT` version is not checked.

> src/server/ZT_processMessage_test.go - TestStep9Routing, TestStep7Class

## 17 Zone files loaded at start-up

Zone files (`-z`, [format](#zone-file-format)) MUST be loaded at start-up.

> src/config/zone/ZT_zone_test.go - TestLoadValid

> src/config/ZT_parse_test.go - TestParseRepeatedFiles

## 18 Mandatory record types

`SOA`, `NS`, `A`, `AAAA`, `CNAME`, and `MX` MUST be supported; other IANA-registered types MAY be.

> src/config/zone/ZT_zone_test.go - TestLoadValid

> src/server/ZT_localResponse_test.go - TestLocalQueriedType

## 19 Unsupported type skipped with warning

A record of a registered but unsupported type MUST be skipped with a warning on `stderr`, its owner still existing.

> src/config/zone/ZT_zone_test.go - TestLoadSkipsUnsupportedType

> src/ZT_main_test.go - TestUnsupportedTypeSkipped

## 20 Longest apex wins

among nested zones the longest apex MUST win.

> src/config/zone/ZT_zone_test.go - TestLoadNestedZones

## 21 Queried type in answer

Records of the queried type MUST be returned in the answer section

> src/server/ZT_localResponse_test.go - TestLocalQueriedType

## 22 ANY returns all record sets

`ANY` MUST return every record set of the name.

> src/server/ZT_localResponse_test.go - TestLocalAny

## 23 CNAME chain

If the name owns a `CNAME` and `QTYPE` is neither `CNAME` nor `ANY`, the `CNAME` MUST be returned and the chain followed for up to 8 hops while the target is in a loaded zone, adding the queried records of the last name reached.

> src/server/ZT_localResponse_test.go - TestLocalCnameChain

## 24 Existing name without type is NOERROR

A name that exists without the queried type MUST get `NOERROR` with an empty answer

> src/server/ZT_localResponse_test.go - TestLocalNegative

## 25 Missing name is NXDOMAIN

a name that does not exist MUST get `NXDOMAIN`.

> src/server/ZT_localResponse_test.go - TestLocalNegative, TestLocalCnameChain

## 26 Negative answers carry SOA

Both MUST carry the `SOA` of the zone containing the last name in the authority section, TTL `min(SOA TTL, SOA MINIMUM)` (RFC 2308).

> src/server/ZT_localResponse_test.go - TestLocalNegative, TestLocalCnameChain

## 27 Zone TTLs unchanged

Zone TTLs MUST be returned unchanged.

> src/server/ZT_localResponse_test.go - TestLocalTtlUnchanged

## 28 Zone names never blocked or forwarded

Names in a loaded zone MUST NOT be blocked or forwarded, even if a blocklist entry covers them.

> src/server/ZT_localResponse_test.go - TestLocalNotBlockedOrForwarded

> src/config/blocklist/ZT_blocklist_test.go - TestLoadSkipsZoneNames

## 29 Blocklists loaded at start-up

Blocklists (`-b`, [format](#blocklist-format)) MUST be loaded at start-up.

> src/config/blocklist/ZT_blocklist_test.go - TestLoadBlocked, TestLoadMoreFiles

> src/config/ZT_parse_test.go - TestParseRepeatedFiles

## 30 Blocked is NXDOMAIN with empty sections

A blocked query MUST get `NXDOMAIN` regardless of `QTYPE`, with empty answer and authority sections.

> src/server/ZT_localResponse_test.go - TestBlocked

## 31 RFC 8484 POST with headers

Queries MUST be sent to the upstream given by `-u` per RFC 8484: `POST`, `Content-Type` and `Accept` `application/dns-message`.

> src/server/ZT_doh_test.go - TestForwardPostHeaders

## 32 Query relayed unchanged except ID

The query MUST be relayed unchanged except for the ID, which SHOULD be 0 (RFC 8484 §4.1).

> src/server/ZT_doh_test.go - TestForwardQueryUnchanged, TestForwardSuccess

## 33 Response carries client's ID

The response MUST carry the client's ID; responses are matched to queries by the HTTP exchange, so two clients using the same ID at once each get their own response.

> src/server/ZT_doh_test.go - TestForwardSuccess, TestForwardSameIdTwoClients

## 34 2xx response relayed unchanged

The DNS message in a `2xx` response MUST be relayed unchanged except for the ID and [truncation](#responses), whatever its `RCODE`.

> src/server/ZT_doh_test.go - TestForwardResponseUnchanged, TestForwardQnameCaseInsensitive

## 35 SERVFAIL as soon as known

The proxy MUST answer `SERVFAIL` as soon as one of these is known, and not before: the upstream hostname does not resolve; the connection or TLS handshake fails; a final non-`2xx` HTTP response arrives (redirects MUST NOT be followed); the body is invalid; the outstanding-request cap is hit; the proxy is shutting down; the timeout `-w` (covering resolution, connection, handshake, request, and response) elapses.

> src/server/ZT_doh_test.go - TestForwardServfail, TestForwardUnreachable, TestForwardServfailWhenKnown

> src/ZT_main_test.go - TestSignalStops

> outstanding-request cap not implemented (MAY), so not tested

## 36 Redirects not followed

(redirects MUST NOT be followed)

> src/server/ZT_doh_test.go - TestForwardRedirectNotFollowed

## 37 TLS verification

The upstream certificate chain and hostname MUST be verified against `SSL_CERT_FILE` when set, otherwise the system trust store, unless `--insecure` is given.

> src/server/ZT_doh_test.go - TestForwardTlsVerification

> src/ZT_main_test.go - TestSslCertFile

## 38 HTTP/1.1 only upstream

The proxy MUST work with an upstream offering HTTP/1.1 only

> src/server/ZT_doh_test.go - TestForwardHttp11Only

## 39 No parallelism limit below cap

and its connection handling MUST NOT limit parallelism below the outstanding-request cap.

> src/server/ZT_doh_test.go - TestForwardParallel

## 40 Caching off by default

If implemented it MUST be off by default

> src/server/ZT_doh_test.go - TestForwardOneRequestPerQuery

## 41 One upstream request per forwarded query

and with caching off every `forwarded` query MUST cause exactly one upstream request (a transparent resend on a connection closed by the upstream does not count).

> src/server/ZT_doh_test.go - TestForwardOneRequestPerQuery

## 42 Built response header and question

Every response the proxy builds (`local`, `blocked`, `invalid`, `forwarded SERVFAIL`) MUST have `QR` = 1; `OPCODE`, `RD`, `CD` copied from the query; `RA` = 1; `AD` = `Z` = 0; `AA` = 1 only for `local`; the client's ID; and the question copied byte-for-byte if it was parsed, otherwise `QDCOUNT` = 0.

> src/server/ZT_buildResponses_test.go - TestBuiltResponseHeader

> src/server/ZT_processMessage_test.go - TestStep3Opcode, TestStep4QdCount, TestStep5Question, TestStep6Sections, TestStep7Class, TestStep8Transfer

## 43 OPT echoed when query had one

If a query that passed step 6 carries an `OPT`, every response the proxy builds MUST carry an `OPT` with version 0, no options, payload size ≥ 1232

> src/server/ZT_buildResponses_test.go - TestBuiltResponseHeader

> src/server/ZT_processMessage_test.go - TestStep7Class, TestStep8Transfer

> src/server/ZT_udpLimitting_test.go - TestHeaderOnlyResponse

## 44 No OPT otherwise

otherwise it MUST NOT carry one.

> src/server/ZT_buildResponses_test.go - TestBuiltResponseHeader

> src/server/ZT_processMessage_test.go - TestStep3Opcode, TestStep4QdCount, TestStep5Question, TestStep6Sections, TestStep8Transfer

## 45 UDP truncation

A larger response MUST be replaced by its own header with `TC` = 1 and `ANCOUNT` = `NSCOUNT` = 0, the question, and its own `OPT` if the query had one (`ARCOUNT` 1, else 0).

> src/server/ZT_udpLimitting_test.go - TestUdpLimit, TestHeaderOnlyResponse

> src/server/ZT_listener_test.go - TestUdpTruncatedTcpNot

## 46 TCP not truncated

TCP responses MUST NOT be truncated.

> src/server/ZT_listener_test.go - TestUdpTruncatedTcpNot

## 47 Files fully parsed at start-up

Zone files and blocklists MUST be fully parsed at start-up.

> src/config/zone/ZT_zone_test.go - TestLoadErrors

> src/config/blocklist/ZT_blocklist_test.go - TestLoadErrors

> src/config/ZT_parse_test.go - TestParseBadFileContent

## 48 File error prints location and exits 78

On any error from their format sections, an unreadable file, or two zones with the same apex, the proxy MUST print `<file>:<line>: <message>` on `stderr` and exit non-zero (`EX_CONFIG` 78) before serving anything.

> src/ZT_main_test.go - TestBadFilesExitConfig

> src/config/zone/ZT_zone_test.go - TestLoadErrors, TestLoadSameApexTwice, TestLoadMissingFile

> src/config/blocklist/ZT_blocklist_test.go - TestLoadErrors, TestLoadMissingFile

## 49 Start-up within 5 s

Start-up (files loaded, sockets bound) MUST finish within 5 s for 10 zone files and 200 000 blocklist entries

> src/ZT_main_test.go - TestStartupTime

## 50 listening on lines

then the proxy MUST print `listening on <address>:<port>` per socket on `stderr` (IPv6 in brackets); tests wait for these lines.

> src/ZT_main_test.go - TestStartupTime, TestListeningIpv6Brackets

## 51 SIGINT and SIGTERM shutdown

After that, `SIGINT` or `SIGTERM` MUST stop accepting messages, answer in-flight queries `SERVFAIL`, log them, and exit 0 within 2 s.

> src/ZT_main_test.go - TestSignalStops

## 52 Signal before start-up exits non-zero

A signal before the `listening on` lines MUST exit non-zero.

> src/ZT_main_test.go - TestSignalBeforeListening

## 53 Response times

`local`, `blocked`, and `invalid` responses MUST arrive within 200 ms (after one warm-up query), `forwarded` within `TIMEOUT` + 1 s.

> src/server/ZT_listener_test.go - TestResponseTimes

## 54 Bad arguments exit 64

A repeated single-valued option, a value out of range, or a `-u` that is not an `http(s)` URL MUST exit non-zero (`EX_USAGE` 64) with a message on `stderr`.

> src/ZT_main_test.go - TestBadArgsExitUsage

> src/config/ZT_parse_test.go - TestParseResult

## 55 Zone grammar accepted

The master file format of RFC 1035 §5 with `$TTL` (RFC 2308) and `AAAA` (RFC 3596), restricted to this grammar; the proxy MUST accept it

> src/config/zone/ZT_zone_test.go - TestLoadValid, TestLoadOwnerForms, TestLoadWithoutOrigin, TestLoadComments, TestLoadDifferentTtlsForDifferentTypes

## 56 Anything else in zone rejected

and MUST reject anything else at start-up:

> src/config/zone/ZT_zone_test.go - TestLoadErrors, TestLoadSameApexTwice

## 57 Blocklist token is domain name

Every other token MUST be a domain name of 1..127 labels of 1..63 letters, digits, `-`, or `_`, at most 253 characters excluding an optional trailing dot.

> src/config/blocklist/ZT_blocklist_test.go - TestLoadErrors, TestLoadBlocked

## 58 Digits-only and hosts(5) names ignored

Each name is an entry, except that names of digits and dots only (this covers a leading IPv4 address) and the hosts(5) header names `localhost`, `localhost.localdomain`, `local`, `broadcasthost`, `ip6-localhost`, `ip6-loopback`, `ip6-localnet`, `ip6-mcastprefix`, `ip6-allnodes`, `ip6-allrouters`, `ip6-allhosts` MUST be ignored.

> src/config/blocklist/ZT_blocklist_test.go - TestLoadBlocked

## 59 One log line per message

Each received message MUST produce exactly one line on `stdout`, written as a single flushed write after the response was sent or the message dropped

> src/ZT_main_test.go - TestQueryLog, TestExecutionExamples

## 60 Log lines do not interleave

lines MUST NOT interleave and their order across messages is unspecified.

> src/ZT_main_test.go - TestQueryLog

## 61 IPv4-mapped logged as IPv4

IPv4-mapped addresses from a dual-stack socket MUST be printed as IPv4.

> src/server/ZT_listener_test.go - TestNormalizeClient

## 62 Execution examples match

timestamps, client ports, query IDs, TTLs, and the content of forwarded responses vary, while flags, sections, verdicts, and the log format MUST match.

> src/ZT_main_test.go - TestExecutionExamples

## 63 No dependency on particular upstream

evaluation uses an upstream chosen by the instructors, so the proxy MUST NOT depend on a particular one.

> src/server/ZT_doh_test.go - every TestForward\* runs against own throwaway upstream

> src/ZT_main_test.go - TestExecutionExamples, TestSslCertFile

## 64 README content

Beyond the guidelines, your `README.md` MUST describe:

> not tested - README content

# ASSIGNMENT-GLOBAL.md

## 1 Communication in issues

All communication regarding project assignments MUST be held in issues in the respective project repositories.

> not tested - communication rule

## 2 Own decisions documented

Where neither this document nor the assignment defines a behavior, you MAY choose it, but you MUST document the decision in `README.md`.

> not tested - README content

## 3 No own download logic

the `Makefile` and the program MUST NOT implement their own download logic.

> not tested - design rule

## 4 Makefile works in unmodified environment

Your `Makefile` MUST work with the unmodified environment.

> not tested - `make test` run inside devShell proves it

## 5 README records dev-envs commit

your `README.md` MUST record the `dev-envs` commit you tested against (`git -C dev-envs rev-parse HEAD`), so that an environment change can be told from a project defect.

> not tested - README content

## 6 No elevated privileges

otherwise it runs unprivileged and MUST NOT require elevated privileges.

> src/ZT_main_test.go - every test runs binary unprivileged with `-p` above 1024

## 7 Build and run in devShell

The project MUST build and run in that `devShell`.

> src/ZT_build_test.go - TestMakeBuildsExecutable

> src/ZT_main_test.go - TestMain builds and every test runs binary

## 8 Root-level Makefile

A root-level `Makefile` MUST be provided.

> src/ZT_build_test.go - TestMakeNixDevShellName, TestMakeBuildsExecutable, TestZipArchive

## 9 NixDevShellName prints one name

`make NixDevShellName` MUST print exactly one `devShell` name from the table above; the stripped `stdout` is used.

> src/ZT_build_test.go - TestMakeNixDevShellName

## 10 make produces executable

`make` MUST produce the executable named by the assignment in the repository root, as a standalone executable file (`chmod +x`).

> src/ZT_build_test.go - TestMakeBuildsExecutable

## 11 Launcher script uses exec

a launcher script MUST `exec` the runtime so that signals sent to `./<executable>` reach the program and its exit code is the program's.

> not tested - Go builds binary, no launcher script

## 12 make test runs tests

`make test` MUST run your automated tests (see [Testing](#testing)).

> not tested - `make test` itself runs `go test ./src/...`

## 13 No env, config or input needed

No other preparation is done, so the program MUST NOT need environment variables, configuration files, additional `make` targets, or interactive input unless the assignment says so.

> src/ZT_main_test.go - TestRunsWithoutEnvironment

## 14 Program behavior

The program MUST:

- implement the assignment's command-line interface exactly as specified (synopsis plus option list; additional optional parameters MAY be added) and accept arguments in any order unless the assignment says otherwise;
- treat the value `-` as `stdin` or `stdout` wherever the assignment allows a file or a stream, and default to the stream when the argument is omitted, unless the assignment says otherwise;
- reproduce the assignment's execution examples exactly;
- print usage on `-h` / `--help` to `stdout` and exit with `0`; on invalid or missing arguments exit non-zero with an understandable message on `stderr`;
- write program output to `stdout` and everything else (information, debugging, errors) to `stderr`; when `stdout` carries data, it MUST contain nothing else;
- exit with `0` on success and non-zero on failure, and SHOULD use meaningful exit codes for different error types[^sysexits][^exit_codes];
- not depend on the working directory beyond resolving user-given relative paths, and not create files the user did not ask for;
- handle `SIGINT` and `SIGTERM` at any moment: terminate promptly, release resources, and remove temporary files;
- never crash (for example `SIGSEGV`, division by zero) or hang; automated tests enforce timeouts;
- release operating system resources in every language (no unclosed file descriptors or sockets, no leaked threads or goroutines); in languages without garbage collection (C, C++, Zig, `unsafe` Rust) also manage memory correctly (no leaks, no use after free).
   > CLI - src/config/ZT_parse_test.go - TestParseResult, TestParseDefaults, TestParseValues, TestParseRepeatedFiles

> `-` as stream - not tested - ASSIGNMENT.md overrides it (`-` has no special meaning)

> execution examples - src/ZT_main_test.go - TestExecutionExamples

> help and missing args - src/ZT_main_test.go - TestHelpAndMissingArgs, TestBadArgsExitUsage

> stdout and stderr - src/ZT_main_test.go - TestQueryLog, TestHelpAndMissingArgs, TestStartupTime

> exit codes - src/ZT_main_test.go - TestBindFailExitsUnavailable, TestBadArgsExitUsage, TestBadFilesExitConfig, TestSignalStops

> working directory - src/ZT_main_test.go - TestWorkingDirectory

> signals - src/ZT_main_test.go - TestSignalStops, TestSignalBeforeListening

> no crash or hang - src/ZT_main_test.go - TestSurvivesSigpipeAndDisconnects; src/server/ZT_processMessage_test.go - TestStep1ShortMessage .. TestStep9Routing

> resources released - src/server/ZT_socketBinding_test.go - TestCloseReleasesPorts, TestBindTcpTakenClosesUdp; src/server/ZT_listener_test.go - TestTcpClientClose

## 15 stdout carries nothing else

when `stdout` carries data, it MUST contain nothing else;

> src/ZT_main_test.go - TestQueryLog, TestHelpAndMissingArgs

## 16 Valid UTF-8

Source code, documentation, and program output MUST be valid UTF-8 text

> src/ZT_build_test.go - TestSourcesUtf8

> src/ZT_main_test.go - TestQueryLog

## 17 Comments in English

source code comments MUST be in English.

> not tested - language of comments

## 18 Split into modules and functions

Source code MUST be split into meaningful modules and functions; monolithic single-file solutions are not acceptable.

> not tested - design rule

## 19 Platform-dependent behavior marked

Platform-dependent behavior MUST be marked as such in the code.

> not tested - code review

## 20 Own automated tests

You MUST provide your own automated tests, run by `make test`, using the language's native testing framework where one exists.

> every src/\*_/_\_test.go - Go `testing` package

## 21 AI tests marked

Tests created with AI assistance MUST be marked ([AI-USAGE.md](AI-USAGE.md)).

> src/ZT_build_test.go - TestAiTestsMarked

## 22 Reproducible testing section

The testing section of `README.md` MUST make the tests reproducible: what was tested, why, how, in which environment (topology, software versions, the `dev-envs` commit), and with which inputs, expected outputs, and actual outputs.

> not tested - README content

## 23 Private Gitea repository

You MUST develop in a **private** Git repository on the faculty [Gitea](https://git.fit.vutbr.cz/) with a history of multiple commits; commit messages SHOULD follow [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/).

> not tested - repository settings

## 24 Read access for instructors

You MUST grant **Read** access to every instructor of your course listed in [Instructors](#instructors).

> not tested - repository settings

## 25 Archive content

The archive MUST:

- extract with `unzip` in the reference environment without errors or warnings;
- contain your repository contents: all source code and stand-alone libraries needed to build and run, and in the root a working `Makefile`, `README.md`, `LICENSE` (a license of your choice), and `CHANGELOG.md` listing the implemented functionality and known limitations (or stating explicitly that none are known);
- contain no build artifacts, `.git` directory, temporary files, or nested archives.
   > src/ZT_build_test.go - TestZipArchive

## 26 README minimum content

`README.md` is written in Czech, Slovak, or English and MUST contain at least:

> not tested - README content

## 27 Adopted code licensed and marked

Code adopted from elsewhere MUST be used according to its license and marked in the source together with its author.

> not tested - code review

## 28 AI not writing core

AI MAY support research, documentation, the `Makefile`, and tests, but MUST NOT write or refactor the core of the solution

> not tested - process rule

## 29 Every AI use marked

and every use MUST be marked.

> src/ZT_build_test.go - TestAiTestsMarked

> README `Use of AI` section - not tested

## 30 Explain at oral defence

Every project is defended in person by its author, who MUST explain and justify the design, the implementation, the tests, and the documentation.

> not tested - oral defence
