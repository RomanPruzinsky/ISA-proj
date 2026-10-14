/** This test file was generated with the help of an AI tool (Claude) */

package main

import (
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
	"unicode/utf8"
	"xpruzir00/isa-proj/src/consts/print"

	"github.com/miekg/dns"
)

// UPSTREAM: Upstream refusing every connection
const UPSTREAM = "http://127.0.0.1:1"

// EXAMPLE_ZONE: `home.lan.zone` from assignment
const EXAMPLE_ZONE = `$ORIGIN home.lan.
$TTL 3600
@       IN SOA   ns1.home.lan. admin.home.lan. 2026091401 7200 3600 1209600 3600
@       IN NS    ns1
@       IN MX    10 mail
ns1     IN A     192.168.1.1
router  IN A     192.168.1.1
router  IN AAAA  fd00:cafe::1
nas     IN A     192.168.1.20
mail    IN A     192.168.1.25
media   IN CNAME nas
`

// EXAMPLE_ADS: `ads.txt` from assignment
const EXAMPLE_ADS = `# advertising
ads.example.com
0.0.0.0 tracker.example.net telemetry.example.net
`

// logRegex: Query log line regex from assignment
var logRegex = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(Z|[+-]\d{2}:\d{2}) ((?:\d{1,3}\.){3}\d{1,3}|\[[0-9a-f:]+\]):\d{1,5} (-|\.|(?:(?:[^\sA-Z\\.;()@$"]|\\[0-9]{3}|\\[.;()@$"\\])+\.)+) (-|[A-Z][A-Z0-9-]*|TYPE\d+) (local|blocked|forwarded|invalid|dropped) (-|[A-Z]+|RCODE\d+)$`)

// binary: Path of built `isa-dnsproxy`
var binary string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "isa-dnsproxy")
	if err != nil {
		print.Err("%s", err)
		os.Exit(1)
	}
	binary = filepath.Join(dir, "isa-dnsproxy")
	output, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput()
	if err != nil {
		print.Err("build failed: %s", output)
		os.Exit(1)
	}

	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// proxy: Running binary with its output lines
type proxy struct {
	cmd      *exec.Cmd
	addr     string
	stdout   chan string
	stderr   chan string
	exited   chan struct{}
	exitCode int
}

// lineWriter: Sends every written line into `lines`
type lineWriter struct {
	lines chan string
	rest  string
}

func (w *lineWriter) Write(p []byte) (int, error) {
	w.rest += string(p)
	for {
		line, rest, found := strings.Cut(w.rest, "\n")
		if !found {
			return len(p), nil
		}
		w.lines <- line
		w.rest = rest
	}
}

// launch: Starts binary with `env` added and `args`, kills it after test
func launch(t *testing.T, env []string, args ...string) *proxy {
	t.Helper()
	cmd := exec.Command(binary, args...)
	cmd.Env = append(os.Environ(), env...)
	return launchCmd(t, cmd)
}

// launchCmd: Starts `cmd` collecting its output lines, kills it after test
func launchCmd(t *testing.T, cmd *exec.Cmd) *proxy {
	t.Helper()
	p := &proxy{
		cmd:    cmd,
		stdout: make(chan string, 10000),
		stderr: make(chan string, 10000),
		exited: make(chan struct{}),
	}
	p.cmd.Stdout = &lineWriter{lines: p.stdout}
	p.cmd.Stderr = &lineWriter{lines: p.stderr}
	if err := p.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	go func() {
		p.cmd.Wait()
		p.exitCode = p.cmd.ProcessState.ExitCode()
		close(p.exited)
	}()
	t.Cleanup(func() {
		p.cmd.Process.Kill()
		<-p.exited
	})
	return p
}

// startProxy: Launches binary on free port of 127.0.0.1 with `env` and `args`, waits for `listening on` lines
func startProxy(t *testing.T, env []string, args ...string) *proxy {
	t.Helper()
	port := freePort(t)
	p := launch(t, env, append([]string{"-a", "127.0.0.1", "-p", port}, args...)...)
	p.addr = "127.0.0.1:" + port
	waitListening(t, p)
	return p
}

// waitListening: Returns `listening on` lines of both sockets of `p`, fails after 5 s
func waitListening(t *testing.T, p *proxy) []string {
	t.Helper()
	return []string{
		waitLine(t, p.stderr, "listening on", 5*time.Second),
		waitLine(t, p.stderr, "listening on", 5*time.Second),
	}
}

// waitExit: Returns exit code of `p`, fails after `timeout`
func (p *proxy) waitExit(t *testing.T, timeout time.Duration) int {
	t.Helper()
	select {
	case <-p.exited:
		return p.exitCode
	case <-time.After(timeout):
		t.Fatalf("not exited within %v", timeout)
		return 0
	}
}

// waitLine: Returns first line of `lines` containing `text`, fails after `timeout`
func waitLine(t *testing.T, lines chan string, text string, timeout time.Duration) string {
	t.Helper()
	deadline := time.After(timeout)
	for {
		select {
		case line := <-lines:
			if strings.Contains(line, text) {
				return line
			}
		case <-deadline:
			t.Fatalf("no line with %q within %v", text, timeout)
		}
	}
}

// drain: Returns lines currently waiting in `lines`
func drain(lines chan string) []string {
	var out []string
	for {
		select {
		case line := <-lines:
			out = append(out, line)
		default:
			return out
		}
	}
}

// freePort: Returns port free on 127.0.0.1
func freePort(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
}

// writeFile: Creates file `name` with `content` in temporary dir, returns its path
func writeFile(t *testing.T, name string, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// bigBlocklist: Writes blocklist of 200 000 entries, returns its path
func bigBlocklist(t *testing.T) string {
	t.Helper()
	var builder strings.Builder
	for i := range 200000 {
		fmt.Fprintf(&builder, "host%d.example.com\n", i)
	}
	return writeFile(t, "big.txt", builder.String())
}

// newQuery: Returns query for `name` and `qType`
func newQuery(name string, qType uint16) *dns.Msg {
	query := new(dns.Msg)
	query.SetQuestion(name, qType)
	return query
}

// exchange: Sends `query` to `addr` over `network`, returns response
func exchange(t *testing.T, network string, addr string, query *dns.Msg) *dns.Msg {
	t.Helper()
	client := dns.Client{Net: network, Timeout: 5 * time.Second}
	response, _, err := client.Exchange(query, addr)
	if err != nil {
		t.Fatalf("%s %s: %v", network, addr, err)
	}
	return response
}

// echoHandler: Answers every query with itself with QR and RA set after `delay`
func echoHandler(delay time.Duration) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		select {
		case <-time.After(delay):
		case <-r.Context().Done():
			return
		}
		if len(body) > 3 {
			body[2] |= 0x80
			body[3] |= 0x80
		}
		w.Header().Set("Content-Type", "application/dns-message")
		w.Write(body)
	}
}

// TestTestHelpersNotImported: Program does not import `testing` or `httptest`
func TestTestHelpersNotImported(t *testing.T) {
	output, err := exec.Command("go", "list", "-deps", ".").Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, pkg := range strings.Fields(string(output)) {
		if pkg == "testing" || pkg == "net/http/httptest" {
			t.Errorf("program imports %s", pkg)
		}
	}
}

// TestBindFailExitsUnavailable: Port in use exits with 69
func TestBindFailExitsUnavailable(t *testing.T) {
	taken, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer taken.Close()
	port := strconv.Itoa(taken.Addr().(*net.TCPAddr).Port)

	p := launch(t, nil, "-u", UPSTREAM, "-a", "127.0.0.1", "-p", port)

	if code := p.waitExit(t, 5*time.Second); code != 69 {
		t.Errorf("exit %d, want 69", code)
	}
}

// TestBadArgsExitUsage: Repeated option, value out of range or non http(s) `-u` exits 64 with stderr message
func TestBadArgsExitUsage(t *testing.T) {
	tests := [][]string{
		{"-u", UPSTREAM, "-u", UPSTREAM},
		{"-u", UPSTREAM, "-p", "53", "-p", "54"},
		{"-u", UPSTREAM, "-w", "1", "-w", "2"},
		{"-u", UPSTREAM, "-a", "127.0.0.1", "-a", "127.0.0.1"},
		{"-u", UPSTREAM, "-p", "0"},
		{"-u", UPSTREAM, "-p", "65536"},
		{"-u", UPSTREAM, "-w", "0"},
		{"-u", UPSTREAM, "-w", "3601"},
		{"-u", "ftp://example.com/dns-query"},
		{"-u", "example.com"},
	}
	for _, args := range tests {
		p := launch(t, nil, args...)

		if code := p.waitExit(t, 5*time.Second); code != 64 {
			t.Errorf("%v: exit %d, want 64", args, code)
		}
		if len(drain(p.stderr)) == 0 {
			t.Errorf("%v: no message on stderr", args)
		}
	}
}

// TestBadFilesExitConfig: Bad zone or blocklist prints `<file>:<line>: <message>` and exits 78 before serving
func TestBadFilesExitConfig(t *testing.T) {
	goodZone := writeFile(t, "good.zone", EXAMPLE_ZONE)
	badZone := writeFile(t, "bad.zone", "$ORIGIN home.lan.\n$TTL 60\nwww IN A 999.1.1.1\n")
	badList := writeFile(t, "bad.txt", "ok.example.com\nbad!name.com\n")
	missing := filepath.Join(t.TempDir(), "missing")

	tests := []struct {
		args []string
		want string
	}{
		{[]string{"-z", badZone}, badZone + ":3: "},
		{[]string{"-b", badList}, badList + ":2: "},
		{[]string{"-z", missing}, missing + ":"},
		{[]string{"-b", missing}, missing + ":"},
		{[]string{"-z", goodZone, "-z", goodZone}, goodZone + ":"},
	}
	for _, test := range tests {
		args := append([]string{"-u", UPSTREAM, "-a", "127.0.0.1", "-p", freePort(t)}, test.args...)
		p := launch(t, nil, args...)

		if code := p.waitExit(t, 5*time.Second); code != 78 {
			t.Errorf("%v: exit %d, want 78", test.args, code)
		}
		lines := drain(p.stderr)
		if len(lines) == 0 || !strings.HasPrefix(lines[0], test.want) {
			t.Errorf("%v: stderr %q, want prefix %q", test.args, lines, test.want)
		}
		for _, line := range lines {
			if strings.Contains(line, "listening on") {
				t.Errorf("%v: started serving", test.args)
			}
		}
	}
}

// TestStartupTime: 10 zones and 200 000 blocklist entries load within 5 s, then `listening on` per socket
func TestStartupTime(t *testing.T) {
	var args []string
	for i := range 10 {
		content := fmt.Sprintf("$ORIGIN zone%d.lan.\n$TTL 60\n@ IN SOA ns. admin. 1 1 1 1 1\nwww IN A 10.0.0.1\n", i)
		args = append(args, "-z", writeFile(t, fmt.Sprintf("zone%d", i), content))
	}
	args = append(args, "-b", bigBlocklist(t))
	port := freePort(t)

	start := time.Now()
	p := launch(t, nil, append([]string{"-u", UPSTREAM, "-a", "127.0.0.1", "-p", port}, args...)...)
	for _, line := range waitListening(t, p) {
		if line != "listening on 127.0.0.1:"+port {
			t.Errorf("got %q", line)
		}
	}

	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("start-up took %v", elapsed)
	}
}

// TestListeningIpv6Brackets: `listening on` writes IPv6 address in brackets
func TestListeningIpv6Brackets(t *testing.T) {
	l, err := net.Listen("tcp6", "[::1]:0")
	if err != nil {
		t.Skip("no IPv6 loopback")
	}
	port := strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
	l.Close()

	p := launch(t, nil, "-u", UPSTREAM, "-a", "::1", "-p", port)

	for _, line := range waitListening(t, p) {
		if line != "listening on [::1]:"+port {
			t.Errorf("got %q", line)
		}
	}
}

// TestSignalStops: SIGINT and SIGTERM answer in-flight query SERVFAIL, log it and exit 0 within 2 s
func TestSignalStops(t *testing.T) {
	for _, signal := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM} {
		t.Run(signal.String(), func(t *testing.T) {
			upstream := httptest.NewServer(echoHandler(5 * time.Second))
			t.Cleanup(upstream.Close)
			p := startProxy(t, nil, "-u", upstream.URL, "-w", "10")

			responses := make(chan *dns.Msg, 1)
			go func() {
				client := dns.Client{Timeout: 5 * time.Second}
				response, _, _ := client.Exchange(newQuery("www.example.com.", dns.TypeA), p.addr)
				responses <- response
			}()
			time.Sleep(300 * time.Millisecond)

			p.cmd.Process.Signal(signal)
			start := time.Now()
			code := p.waitExit(t, 3*time.Second)

			if elapsed := time.Since(start); code != 0 || elapsed > 2*time.Second {
				t.Errorf("exit %d after %v", code, elapsed)
			}
			if response := <-responses; response == nil || response.Rcode != dns.RcodeServerFailure {
				t.Errorf("in-flight query got %v", response)
			}
			line := waitLine(t, p.stdout, "www.example.com.", time.Second)
			if !strings.HasSuffix(line, " forwarded SERVFAIL") {
				t.Errorf("log %q", line)
			}
		})
	}
}

// TestSignalBeforeListening: Signal during start-up exits non-zero
func TestSignalBeforeListening(t *testing.T) {
	p := launch(t, nil, "-u", UPSTREAM, "-a", "127.0.0.1", "-p", freePort(t), "-b", bigBlocklist(t))
	p.cmd.Process.Signal(syscall.SIGTERM)

	code := p.waitExit(t, 5*time.Second)

	for _, line := range drain(p.stderr) {
		if strings.Contains(line, "listening on") {
			t.Fatalf("signal came after start-up")
		}
	}
	if code == 0 {
		t.Errorf("exit 0, want non-zero")
	}
}

// TestSurvivesSigpipeAndDisconnects: Clients leaving mid-message or before response and SIGPIPE do not kill proxy
func TestSurvivesSigpipeAndDisconnects(t *testing.T) {
	p := startProxy(t, nil, "-u", UPSTREAM, "-z", writeFile(t, "zone", EXAMPLE_ZONE))
	packed, _ := newQuery("router.home.lan.", dns.TypeA).Pack()

	midMessage, err := net.Dial("tcp", p.addr)
	if err != nil {
		t.Fatal(err)
	}
	midMessage.Write([]byte{0, byte(len(packed)), 0x12})
	midMessage.Close()

	for range 20 {
		beforeResponse, err := net.Dial("tcp", p.addr)
		if err != nil {
			t.Fatal(err)
		}
		beforeResponse.Write(append([]byte{0, byte(len(packed))}, packed...))
		beforeResponse.Close()
	}

	p.cmd.Process.Signal(syscall.SIGPIPE)
	time.Sleep(200 * time.Millisecond)

	for _, network := range []string{"udp", "tcp"} {
		if response := exchange(t, network, p.addr, newQuery("router.home.lan.", dns.TypeA)); response.Rcode != dns.RcodeSuccess {
			t.Errorf("%s got %s", network, dns.RcodeToString[response.Rcode])
		}
	}
}

// TestQueryLog: Every message gives exactly one valid log line, also when many arrive at once
func TestQueryLog(t *testing.T) {
	p := startProxy(t, nil,
		"-u", UPSTREAM,
		"-z", writeFile(t, "zone", EXAMPLE_ZONE),
		"-b", writeFile(t, "ads", EXAMPLE_ADS),
	)
	invalid := newQuery("router.home.lan.", dns.TypeA)
	invalid.Question[0].Qclass = dns.ClassCHAOS
	queries := []*dns.Msg{
		newQuery("router.home.lan.", dns.TypeA),
		newQuery("printer.home.lan.", dns.TypeAAAA),
		newQuery("www.ads.example.com.", dns.TypeHTTPS),
		newQuery("www.example.com.", dns.TypeANY),
		invalid,
	}

	var wg sync.WaitGroup
	for i := range 50 {
		wg.Go(func() {
			client := dns.Client{Timeout: 5 * time.Second}
			client.Exchange(queries[i%len(queries)].Copy(), p.addr)
		})
	}
	wg.Wait()
	exchange(t, "tcp", p.addr, newQuery("nas.home.lan.", dns.TypeA))
	short, err := net.Dial("udp", p.addr)
	if err != nil {
		t.Fatal(err)
	}
	short.Write([]byte{1, 2, 3})
	short.Close()
	time.Sleep(500 * time.Millisecond)

	lines := drain(p.stdout)
	if len(lines) != 52 {
		t.Errorf("%d log lines, want 52", len(lines))
	}
	for _, line := range lines {
		if !logRegex.MatchString(line) || !utf8.ValidString(line) {
			t.Errorf("bad log line %q", line)
		}
	}
}

// TestSslCertFile: Upstream certificate and hostname are verified against `SSL_CERT_FILE`
func TestSslCertFile(t *testing.T) {
	upstream := httptest.NewTLSServer(echoHandler(0))
	t.Cleanup(upstream.Close)
	block := &pem.Block{Type: "CERTIFICATE", Bytes: upstream.Certificate().Raw}
	env := []string{"SSL_CERT_FILE=" + writeFile(t, "cert.pem", string(pem.EncodeToMemory(block)))}
	parsed, _ := url.Parse(upstream.URL)

	trusted := startProxy(t, env, "-u", upstream.URL)
	if response := exchange(t, "udp", trusted.addr, newQuery("www.example.com.", dns.TypeA)); response.Rcode != dns.RcodeSuccess {
		t.Errorf("trusted upstream got %s", dns.RcodeToString[response.Rcode])
	}

	wrongName := startProxy(t, env, "-u", "https://localhost:"+parsed.Port())
	if response := exchange(t, "udp", wrongName.addr, newQuery("www.example.com.", dns.TypeA)); response.Rcode != dns.RcodeServerFailure {
		t.Errorf("wrong hostname got %s", dns.RcodeToString[response.Rcode])
	}
}

// TestExecutionExamples: Assignment examples give same flags, sections, verdicts and log lines
func TestExecutionExamples(t *testing.T) {
	upstream := httptest.NewServer(echoHandler(0))
	t.Cleanup(upstream.Close)
	p := startProxy(t, nil,
		"-u", upstream.URL,
		"-z", writeFile(t, "home.lan.zone", EXAMPLE_ZONE),
		"-b", writeFile(t, "ads.txt", EXAMPLE_ADS),
	)

	tests := []struct {
		network   string
		name      string
		qType     uint16
		rcode     int
		aa        bool
		answer    int
		authority int
		log       string
	}{
		{"udp", "router.home.lan.", dns.TypeA, dns.RcodeSuccess, true, 1, 0, " router.home.lan. A local NOERROR"},
		{"udp", "media.home.lan.", dns.TypeA, dns.RcodeSuccess, true, 2, 0, " media.home.lan. A local NOERROR"},
		{"udp", "printer.home.lan.", dns.TypeA, dns.RcodeNameError, true, 0, 1, " printer.home.lan. A local NXDOMAIN"},
		{"udp", "www.ads.example.com.", dns.TypeAAAA, dns.RcodeNameError, false, 0, 0, " www.ads.example.com. AAAA blocked NXDOMAIN"},
		{"tcp", "www.fit.vut.cz.", dns.TypeA, dns.RcodeSuccess, false, 0, 0, " www.fit.vut.cz. A forwarded NOERROR"},
	}
	for _, test := range tests {
		query := newQuery(test.name, test.qType)
		query.SetEdns0(1232, false)

		response := exchange(t, test.network, p.addr, query)

		if response.Rcode != test.rcode || response.Authoritative != test.aa {
			t.Errorf("%s: %s, aa %v", test.name, dns.RcodeToString[response.Rcode], response.Authoritative)
		}
		if !response.Response || !response.RecursionDesired || !response.RecursionAvailable {
			t.Errorf("%s: flags qr %v rd %v ra %v", test.name, response.Response, response.RecursionDesired, response.RecursionAvailable)
		}
		if len(response.Answer) != test.answer || len(response.Ns) != test.authority || len(response.Extra) != 1 {
			t.Errorf("%s: ANSWER %d, AUTHORITY %d, ADDITIONAL %d", test.name, len(response.Answer), len(response.Ns), len(response.Extra))
		}
		if line := waitLine(t, p.stdout, test.log, time.Second); !logRegex.MatchString(line) {
			t.Errorf("bad log line %q", line)
		}
	}
}

// TestUnsupportedTypeSkipped: Registered unsupported type is skipped with stderr warning, its owner exists
func TestUnsupportedTypeSkipped(t *testing.T) {
	zone := writeFile(t, "zone", EXAMPLE_ZONE+"geo IN LOC garbage\n")
	port := freePort(t)

	p := launch(t, nil, "-u", UPSTREAM, "-a", "127.0.0.1", "-p", port, "-z", zone)

	first := waitLine(t, p.stderr, "", 5*time.Second)
	if !strings.Contains(first, "warning") {
		t.Errorf("first stderr line %q, want warning", first)
	}
	waitLine(t, p.stderr, "listening on", 5*time.Second)
	response := exchange(t, "udp", "127.0.0.1:"+port, newQuery("geo.home.lan.", dns.TypeA))
	if response.Rcode != dns.RcodeSuccess || len(response.Answer) != 0 {
		t.Errorf("got %s with %d answers, want NOERROR empty", dns.RcodeToString[response.Rcode], len(response.Answer))
	}
}

// TestHelpAndMissingArgs: `-h` / `--help` print usage to stdout and exit 0, missing args exit non-zero with stderr
func TestHelpAndMissingArgs(t *testing.T) {
	for _, args := range [][]string{{"-h"}, {"--help"}, {"-p", "0", "-x", "--help"}} {
		p := launch(t, nil, args...)

		if code := p.waitExit(t, 5*time.Second); code != 0 {
			t.Errorf("%v: exit %d, want 0", args, code)
		}
		if len(drain(p.stdout)) == 0 || len(drain(p.stderr)) != 0 {
			t.Errorf("%v: usage not on stdout only", args)
		}
	}

	for _, args := range [][]string{{}, {"-p", "5300"}, {"-u"}} {
		p := launch(t, nil, args...)

		if code := p.waitExit(t, 5*time.Second); code == 0 {
			t.Errorf("%v: exit 0, want non-zero", args)
		}
		if len(drain(p.stderr)) == 0 || len(drain(p.stdout)) != 0 {
			t.Errorf("%v: message not on stderr only", args)
		}
	}
}

// TestRunsWithoutEnvironment: Program needs no environment variables or stdin
func TestRunsWithoutEnvironment(t *testing.T) {
	port := freePort(t)
	cmd := exec.Command(binary, "-u", UPSTREAM, "-a", "127.0.0.1", "-p", port, "-z", writeFile(t, "zone", EXAMPLE_ZONE))
	cmd.Env = []string{}

	p := launchCmd(t, cmd)

	waitListening(t, p)
	if response := exchange(t, "udp", "127.0.0.1:"+port, newQuery("router.home.lan.", dns.TypeA)); response.Rcode != dns.RcodeSuccess {
		t.Errorf("got %s", dns.RcodeToString[response.Rcode])
	}
}

// TestWorkingDirectory: Relative paths resolve from working directory and no files are created
func TestWorkingDirectory(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "zone"), []byte(EXAMPLE_ZONE), 0o644)
	os.WriteFile(filepath.Join(dir, "ads"), []byte(EXAMPLE_ADS), 0o644)
	port := freePort(t)
	cmd := exec.Command(binary, "-u", UPSTREAM, "-a", "127.0.0.1", "-p", port, "-z", "zone", "-b", "ads")
	cmd.Dir = dir

	p := launchCmd(t, cmd)
	waitListening(t, p)
	exchange(t, "udp", "127.0.0.1:"+port, newQuery("router.home.lan.", dns.TypeA))
	p.cmd.Process.Signal(syscall.SIGTERM)
	p.waitExit(t, 3*time.Second)

	entries, _ := os.ReadDir(dir)
	if len(entries) != 2 {
		t.Errorf("working directory has %d entries, want only zone and ads", len(entries))
	}
}
