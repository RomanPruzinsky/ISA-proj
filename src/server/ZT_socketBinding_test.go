/** This test file was generated with the help of an AI tool (Claude) */

package server

import (
	"net"
	"net/netip"
	"strconv"
	"testing"
	"time"
	"xpruzir00/isa-proj/src/config"
	"xpruzir00/isa-proj/src/helpers"
)

// bind: Binds server on port 0 with `-a address` and closes it after test
func bind(t *testing.T, address string) *Server {
	cfg := config.DefaultConfig()
	cfg.Port = 0
	if address != "" {
		cfg.Address = netip.MustParseAddr(address)
	}

	srv, err := Bind(cfg)
	if err != nil {
		t.Fatalf("bind failed: %v", err)
	}
	t.Cleanup(srv.Close)
	return srv
}

// requireIPv6: Skips test when machine has no IPv6 loopback
func requireIPv6(t *testing.T) {
	l, err := net.Listen("tcp6", "[::1]:0")
	if err != nil {
		t.Skip("no IPv6 loopback")
	}
	l.Close()
}

// tcpPort: Port of TCP socket, IPv4 one if open
func tcpPort(srv *Server) int {
	tcp := srv.TCP4
	if tcp == nil {
		tcp = srv.TCP6
	}
	return tcp.Addr().(*net.TCPAddr).Port
}

// udpPort: Port of UDP socket
func udpPort(srv *Server) int {
	return srv.UDP4.LocalAddr().(*net.UDPAddr).Port
}

// canDial: Whether TCP connection to `host:port` succeeds
func canDial(host string, port int) bool {
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	conn, err := net.DialTimeout("tcp", addr, time.Second)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

// TestAcceptsUdpAndTcp: Checks both sockets take traffic
func TestAcceptsUdpAndTcp(t *testing.T) {
	srv := bind(t, "127.0.0.1")

	if !canDial("127.0.0.1", tcpPort(srv)) {
		t.Error("TCP connection refused")
	}

	client, err := net.Dial("udp", net.JoinHostPort("127.0.0.1", strconv.Itoa(udpPort(srv))))
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	client.Write([]byte("aa"))

	buf := helpers.BytesArrayOfLength(16)
	srv.UDP4.SetReadDeadline(time.Now().Add(time.Second))
	n, _, _, err := srv.UDP4.ReadFrom(buf)
	if err != nil || string(buf[:n]) != "aa" {
		t.Errorf("UDP datagram not received: %v", err)
	}
}

// TestDefaultIsDualStack: Checks without `-a` both IPv4 and IPv6 are served
func TestDefaultIsDualStack(t *testing.T) {
	requireIPv6(t)
	srv := bind(t, "")

	if !canDial("127.0.0.1", tcpPort(srv)) {
		t.Error("IPv4 refused")
	}
	if !canDial("::1", srv.TCP6.Addr().(*net.TCPAddr).Port) {
		t.Error("IPv6 refused")
	}
}

// TestAddressServesOnlyItsFamily: Checks `0.0.0.0` is IPv4 only and `::` is IPv6 only
func TestAddressServesOnlyItsFamily(t *testing.T) {
	requireIPv6(t)

	v4 := bind(t, "0.0.0.0")
	if !canDial("127.0.0.1", tcpPort(v4)) {
		t.Error("0.0.0.0: IPv4 refused")
	}
	if canDial("::1", tcpPort(v4)) {
		t.Error("0.0.0.0: IPv6 accepted")
	}

	v6 := bind(t, "::")
	if !canDial("::1", tcpPort(v6)) {
		t.Error(":: IPv6 refused")
	}
	if canDial("127.0.0.1", tcpPort(v6)) {
		t.Error(":: IPv4 accepted")
	}
}

// TestBindUdpTaken: Checks bind fails when UDP port is used
func TestBindUdpTaken(t *testing.T) {
	first := bind(t, "127.0.0.1")

	cfg := config.DefaultConfig()
	cfg.Address = netip.MustParseAddr("127.0.0.1")
	cfg.Port = uint16(udpPort(first))

	second, err := Bind(cfg)
	if err == nil {
		second.Close()
		t.Fatal("second bind should fail")
	}
}

// TestBindUdp6TakenWithoutAddress: Checks bind fails when only IPv6 UDP port is used
func TestBindUdp6TakenWithoutAddress(t *testing.T) {
	requireIPv6(t)
	taken, err := net.ListenPacket("udp6", "[::]:0")
	if err != nil {
		t.Fatal(err)
	}
	defer taken.Close()

	cfg := config.DefaultConfig()
	cfg.Port = uint16(taken.LocalAddr().(*net.UDPAddr).Port)

	second, err := Bind(cfg)
	if err == nil {
		second.Close()
		t.Fatal("bind should fail")
	}
}

// TestBindTcpTakenClosesUdp: Checks failed TCP bind does not leave UDP socket open
func TestBindTcpTakenClosesUdp(t *testing.T) {
	taken, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer taken.Close()
	port := taken.Addr().(*net.TCPAddr).Port

	cfg := config.DefaultConfig()
	cfg.Address = netip.MustParseAddr("127.0.0.1")
	cfg.Port = uint16(port)

	srv, err := Bind(cfg)
	if err == nil {
		srv.Close()
		t.Fatal("bind should fail on taken TCP port")
	}

	udp, err := net.ListenPacket("udp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		t.Fatalf("UDP socket leaked: %v", err)
	}
	udp.Close()
}

// TestCloseReleasesPorts: Checks both ports are free again after `Close`
func TestCloseReleasesPorts(t *testing.T) {
	srv := bind(t, "127.0.0.1")
	udp, tcp := udpPort(srv), tcpPort(srv)
	srv.Close()

	u, err := net.ListenPacket("udp", net.JoinHostPort("127.0.0.1", strconv.Itoa(udp)))
	if err != nil {
		t.Errorf("UDP port not released: %v", err)
	} else {
		u.Close()
	}

	l, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(tcp)))
	if err != nil {
		t.Errorf("TCP port not released: %v", err)
	} else {
		l.Close()
	}
}
