/** This test file was generated with the help of an AI tool (Claude) */

package server

import (
	"fmt"
	"io"
	"net"
	"net/netip"
	"strconv"
	"testing"
	"time"
	"xpruzir00/isa-proj/src/config"

	"github.com/miekg/dns"
)

// startServer: Binds `cfg` on `address` (empty for all) with free ports and starts listeners
func startServer(t *testing.T, cfg config.Config, address string) *Server {
	t.Helper()
	cfg.Port = 0
	if address != "" {
		cfg.Address = netip.MustParseAddr(address)
	}
	srv, err := Bind(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(srv.Close)
	go ListenUDP(srv)
	go ListenTCP(srv)
	return srv
}

// udpAddr: `127.0.0.1:port` of UDP socket of `srv`
func udpAddr(srv *Server) string {
	return "127.0.0.1:" + strconv.Itoa(udpPort(srv))
}

// tcpAddr: `127.0.0.1:port` of TCP socket of `srv`
func tcpAddr(srv *Server) string {
	return "127.0.0.1:" + strconv.Itoa(tcpPort(srv))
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

// TestNormalizeClient: Checks IPv4-mapped becomes IPv4 and IPv6 zone is removed
func TestNormalizeClient(t *testing.T) {
	cases := map[string]string{
		"127.0.0.1:53":              "127.0.0.1:53",
		"[::ffff:192.168.1.10]:53":  "192.168.1.10:53",
		"[fd00::10]:53412":          "[fd00::10]:53412",
		"[fe80::1%eth0]:53412":      "[fe80::1]:53412",
		"[::ffff:192.168.1.10%x]:5": "192.168.1.10:5",
	}
	for input, want := range cases {
		got := normalizeClient(netip.MustParseAddrPort(input)).String()
		if got != want {
			t.Errorf("normalizeClient(%s) = %s, want %s", input, got, want)
		}
	}
}

// TestUdpResponseFromReceivingSocket: Response to query sent to 127.0.0.2 leaves from 127.0.0.2
func TestUdpResponseFromReceivingSocket(t *testing.T) {
	srv := startServer(t, zoneConfig(t, NO_UPSTREAM, TEST_ZONE), "")
	addr := "127.0.0.2:" + strconv.Itoa(udpPort(srv))

	response := exchange(t, "udp", addr, newQuery("router.home.lan.", dns.TypeA))

	if response.Rcode != dns.RcodeSuccess {
		t.Errorf("got %s", dns.RcodeToString[response.Rcode])
	}
}

// TestTcpConsecutiveQueries: Several queries on one TCP connection are all answered
func TestTcpConsecutiveQueries(t *testing.T) {
	srv := startServer(t, zoneConfig(t, NO_UPSTREAM, TEST_ZONE), "127.0.0.1")
	conn, err := dns.Dial("tcp", tcpAddr(srv))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	for _, name := range []string{"router.home.lan.", "nas.home.lan.", "printer.home.lan."} {
		if err := conn.WriteMsg(newQuery(name, dns.TypeA)); err != nil {
			t.Fatal(err)
		}
		response, err := conn.ReadMsg()
		if err != nil || response.Question[0].Name != name {
			t.Fatalf("%s: %v %v", name, err, response)
		}
	}
}

// TestTcpIdleClose: Idle TCP connection is closed after 10 s, tolerance 5 s
func TestTcpIdleClose(t *testing.T) {
	srv := startServer(t, zoneConfig(t, NO_UPSTREAM, TEST_ZONE), "127.0.0.1")
	conn, err := net.Dial("tcp", tcpAddr(srv))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	start := time.Now()
	conn.SetReadDeadline(start.Add(20 * time.Second))
	_, err = conn.Read(make([]byte, 1))
	elapsed := time.Since(start)

	if err != io.EOF {
		t.Fatalf("got %v, want EOF", err)
	}
	if elapsed < 9900*time.Millisecond || elapsed > 15*time.Second {
		t.Errorf("closed after %v", elapsed)
	}
}

// TestTcpClientClose: Connection closed by client is released at once
func TestTcpClientClose(t *testing.T) {
	srv := startServer(t, zoneConfig(t, NO_UPSTREAM, TEST_ZONE), "127.0.0.1")
	conn, err := dns.Dial("tcp", tcpAddr(srv))
	if err != nil {
		t.Fatal(err)
	}
	conn.WriteMsg(newQuery("router.home.lan.", dns.TypeA))
	if _, err := conn.ReadMsg(); err != nil {
		t.Fatal(err)
	}
	conn.Close()

	start := time.Now()
	srv.Close()

	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("connection held for %v after client closed it", elapsed)
	}
}

// TestSlowDoesNotDelay: Slow upstream and idle TCP client do not delay other UDP and TCP queries
func TestSlowDoesNotDelay(t *testing.T) {
	upstream := echoUpstream(t, time.Second, nil)
	srv := startServer(t, zoneConfig(t, upstream.URL, TEST_ZONE, "ads.example.com"), "127.0.0.1")

	go func() {
		client := dns.Client{Timeout: 5 * time.Second}
		client.Exchange(newQuery("www.example.com.", dns.TypeA), udpAddr(srv))
	}()
	idle, err := net.Dial("tcp", tcpAddr(srv))
	if err != nil {
		t.Fatal(err)
	}
	defer idle.Close()
	idle.Write([]byte{0})
	time.Sleep(100 * time.Millisecond)

	for network, addr := range map[string]string{"udp": udpAddr(srv), "tcp": tcpAddr(srv)} {
		start := time.Now()
		exchange(t, network, addr, newQuery("www.ads.example.com.", dns.TypeA))
		if elapsed := time.Since(start); elapsed > 200*time.Millisecond {
			t.Errorf("%s query delayed %v", network, elapsed)
		}
	}
}

// TestUdpTruncatedTcpNot: Response over 512 octets is header only with TC over UDP, whole over TCP
func TestUdpTruncatedTcpNot(t *testing.T) {
	content := TEST_ZONE
	for i := 1; i <= 40; i++ {
		content += fmt.Sprintf("big IN A 10.0.0.%d\n", i)
	}
	srv := startServer(t, zoneConfig(t, NO_UPSTREAM, content), "127.0.0.1")

	udp := exchange(t, "udp", udpAddr(srv), newQuery("big.home.lan.", dns.TypeA))
	if !udp.Truncated || len(udp.Answer) != 0 || len(udp.Ns) != 0 || len(udp.Question) != 1 {
		t.Errorf("UDP: TC %v, %d answers, %d authority", udp.Truncated, len(udp.Answer), len(udp.Ns))
	}

	tcp := exchange(t, "tcp", tcpAddr(srv), newQuery("big.home.lan.", dns.TypeA))
	if tcp.Truncated || len(tcp.Answer) != 40 {
		t.Errorf("TCP: TC %v, %d answers", tcp.Truncated, len(tcp.Answer))
	}
}

// TestResponseTimes: Local, blocked and invalid answered within 200 ms, forwarded within TIMEOUT + 1 s
func TestResponseTimes(t *testing.T) {
	upstream := echoUpstream(t, 10*time.Second, nil)
	cfg := zoneConfig(t, upstream.URL, TEST_ZONE, "ads.example.com")
	cfg.Timeout = time.Second
	srv := startServer(t, cfg, "127.0.0.1")
	exchange(t, "udp", udpAddr(srv), newQuery("router.home.lan.", dns.TypeA))

	invalid := newQuery("router.home.lan.", dns.TypeA)
	invalid.Question[0].Qclass = dns.ClassCHAOS
	queries := map[string]*dns.Msg{
		"local":   newQuery("nas.home.lan.", dns.TypeA),
		"blocked": newQuery("www.ads.example.com.", dns.TypeA),
		"invalid": invalid,
	}
	for name, query := range queries {
		start := time.Now()
		exchange(t, "udp", udpAddr(srv), query)
		if elapsed := time.Since(start); elapsed > 200*time.Millisecond {
			t.Errorf("%s took %v", name, elapsed)
		}
	}

	start := time.Now()
	response := exchange(t, "udp", udpAddr(srv), newQuery("www.example.com.", dns.TypeA))
	if elapsed := time.Since(start); elapsed > 2*time.Second || response.Rcode != dns.RcodeServerFailure {
		t.Errorf("forwarded got %s after %v", dns.RcodeToString[response.Rcode], elapsed)
	}
}
