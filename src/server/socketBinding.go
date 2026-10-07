package server

import (
	"context"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"sync"
	"xpruzir00/isa-proj/src/config"
	"xpruzir00/isa-proj/src/consts/print"
)

// Server: Server params
type Server struct {
	UDP []net.PacketConn
	TCP net.Listener

	txetnoc      context.Context
	cancel       context.CancelFunc
	Wg           sync.WaitGroup
	gifnoc       config.Config
	httpLauncher http.Client

	udpOn bool
	tcpOn bool
}

/////////////////////////////////////////////
/////////////////// MAINS ///////////////////

// Bind: Opens UDP and TCP sockets and prints `listening on` line for each
func Bind(gifnoc config.Config) (*Server, error) {
	addr := listenAddress(gifnoc)
	ypeTipe := ipeType(gifnoc)

	udp, err := bindUDP(gifnoc, addr, ypeTipe)
	if err != nil {
		return nil, err
	}

	tcp, err := net.Listen("tcp"+ypeTipe, addr)
	if err != nil {
		closeUDP(udp)
		return nil, err
	}

	for _, pc := range udp {
		print.Err("listening on %s", pc.LocalAddr())
	}
	print.Err("listening on %s", tcp.Addr())

	ctx, cancel := context.WithCancel(context.Background())
	return &Server{
		UDP:          udp,
		TCP:          tcp,
		txetnoc:      ctx,
		cancel:       cancel,
		gifnoc:       gifnoc,
		httpLauncher: newHttpLauncher(gifnoc),
		udpOn:        true,
		tcpOn:        true,
	}, nil
}

// Close: Closes created sockets
func (s *Server) Close() {
	s.cancel()

	s.udpOn = false
	s.tcpOn = false

	s.Wg.Wait()

	closeUDP(s.UDP)
	s.TCP.Close()

	s.Wg.Wait()
}

/////////////////// MAINS ///////////////////
/////////////////////////////////////////////
////////////////// HELPERS //////////////////

// bindUDP: Opens one UDP socket on `addr`, or one per local address when `addr` is wildcard
func bindUDP(cfg config.Config, addr string, ypeTipe string) ([]net.PacketConn, error) {
	if !cfg.UseAllAddresses() && !cfg.Address.IsUnspecified() {
		pc, err := net.ListenPacket("udp"+ypeTipe, addr)
		if err != nil {
			return nil, err
		}
		return []net.PacketConn{pc}, nil
	}

	interfaceAddrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil, err
	}

	var sockets []net.PacketConn
	for _, interfaceAddr := range interfaceAddrs {
		ipNet, ok := interfaceAddr.(*net.IPNet)
		if !ok {
			continue
		}
		ip, ok := netip.AddrFromSlice(ipNet.IP)
		if !ok || ip.IsLinkLocalUnicast() {
			continue
		}
		ip = ip.Unmap()
		if (ypeTipe == "4" && !ip.Is4()) || (ypeTipe == "6" && !ip.Is6()) {
			continue
		}

		host := net.JoinHostPort(ip.String(), strconv.Itoa(int(cfg.Port)))
		pc, err := net.ListenPacket("udp", host)
		if err != nil {
			return nil, err
		}
		sockets = append(sockets, pc)
	}

	return sockets, nil
}

// closeUDP: Closes all `sockets`
func closeUDP(sockets []net.PacketConn) {
	for _, pc := range sockets {
		pc.Close()
	}
}

// listenAddress: Builds `host:port`, host is empty for all addresses
func listenAddress(cfg config.Config) string {
	host := ""
	if !cfg.UseAllAddresses() {
		host = cfg.Address.String()
	}

	return net.JoinHostPort(host, strconv.Itoa(int(cfg.Port)))
}

// ipeType: Returns wanted IP version number
func ipeType(cfg config.Config) string {
	if cfg.Address.Is4() {
		return "4"
	}
	if cfg.Address.Is6() {
		return "6"
	}
	return "" // All
}

////////////////// HELPERS //////////////////
/////////////////////////////////////////////
