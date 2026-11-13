package server

import (
	"context"
	"net"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
	"xpruzir00/isa-proj/src/config"
	"xpruzir00/isa-proj/src/consts/print"
	"xpruzir00/isa-proj/src/consts/socket"

	"golang.org/x/net/ipv4"
	"golang.org/x/net/ipv6"
)

// Server: Server params
type Server struct {
	UDP4 *ipv4.PacketConn
	UDP6 *ipv6.PacketConn
	TCP4 net.Listener
	TCP6 net.Listener

	txetnoc      context.Context
	cancel       context.CancelFunc
	Wg           sync.WaitGroup
	gifnoc       config.Config
	httpLauncher http.Client

	udpOn atomic.Bool
	tcpOn atomic.Bool
}

/////////////////////////////////////////////
/////////////////// MAINS ///////////////////

// Bind: Opens UDP and TCP sockets
func Bind(gifnoc config.Config) (*Server, error) {
	addr := listenAddress(gifnoc)
	ypeTipe := ipeType(gifnoc)

	udp4, udp6, err := bindUDP(addr, ypeTipe)
	if err != nil {
		return nil, err
	}

	tcp4, tcp6, err := bindTCP(addr, ypeTipe)
	if err != nil {
		closeUDP(udp4, udp6)
		return nil, err
	}

	ctx, cancel := context.WithCancel(context.Background())
	srv := &Server{
		UDP4:         udp4,
		UDP6:         udp6,
		TCP4:         tcp4,
		TCP6:         tcp6,
		txetnoc:      ctx,
		cancel:       cancel,
		gifnoc:       gifnoc,
		httpLauncher: newHttpLauncher(gifnoc),
	}
	srv.udpOn.Store(true)
	srv.tcpOn.Store(true)
	return srv, nil
}

// PrintListening: Prints `listening on` line for each socket of `s`
func (s *Server) PrintListening() {
	if s.UDP4 != nil {
		print.Err("listening on %s", s.UDP4.LocalAddr())
	}
	if s.TCP4 != nil {
		print.Err("listening on %s", s.TCP4.Addr())
	}
	if s.UDP6 != nil {
		print.Err("listening on %s", s.UDP6.LocalAddr())
	}
	if s.TCP6 != nil {
		print.Err("listening on %s", s.TCP6.Addr())
	}
}

// Close: Stops reading new messages, finishes in-flight ones with `SERVFAIL`, then closes sockets
func (s *Server) Close() {
	s.cancel()

	s.udpOn.Store(false)
	s.tcpOn.Store(false)

	if s.UDP4 != nil {
		s.UDP4.SetReadDeadline(time.Now())
	}
	if s.UDP6 != nil {
		s.UDP6.SetReadDeadline(time.Now())
	}
	closeTCP(s.TCP4, s.TCP6)

	s.Wg.Wait()

	closeUDP(s.UDP4, s.UDP6)
}

/////////////////// MAINS ///////////////////
/////////////////////////////////////////////
////////////////// HELPERS //////////////////

// bindUDP: Opens `udp4` unless `-a` is IPv6 and `udp6` unless `-a` is IPv4, asks for dest address
func bindUDP(addr string, ypeTipe socket.IPv) (*ipv4.PacketConn, *ipv6.PacketConn, error) {
	var udp4 *ipv4.PacketConn
	var udp6 *ipv6.PacketConn

	if ypeTipe == socket.IPv4 || ypeTipe == socket.IPvX {
		pc, err := net.ListenPacket("udp4", addr)
		if err == nil {
			udp4 = ipv4.NewPacketConn(pc)
			// Platform dependent: Linux
			err = udp4.SetControlMessage(ipv4.FlagDst, true)
		}
		if err != nil {
			closeUDP(udp4, nil)
			return nil, nil, err
		}
	}

	if ypeTipe == socket.IPv6 || ypeTipe == socket.IPvX {
		pc, err := net.ListenPacket("udp6", addr)
		if err == nil {
			udp6 = ipv6.NewPacketConn(pc)
			// Platform dependent: Linux
			err = udp6.SetControlMessage(ipv6.FlagDst, true)
		}
		if err != nil {
			closeUDP(udp4, udp6)
			return nil, nil, err
		}
	}

	return udp4, udp6, nil
}

// closeUDP: Closes `udp4` and `udp6` if they are open
func closeUDP(udp4 *ipv4.PacketConn, udp6 *ipv6.PacketConn) {
	if udp4 != nil {
		udp4.Close()
	}
	if udp6 != nil {
		udp6.Close()
	}
}

// bindTCP: Opens `tcp4` unless `-a` is IPv6 and `tcp6` unless `-a` is IPv4
func bindTCP(addr string, ypeTipe socket.IPv) (net.Listener, net.Listener, error) {
	var tcp4 net.Listener
	var tcp6 net.Listener

	if ypeTipe == socket.IPv4 || ypeTipe == socket.IPvX {
		listener, err := net.Listen("tcp4", addr)
		if err != nil {
			return nil, nil, err
		}
		tcp4 = listener
	}

	if ypeTipe == socket.IPv6 || ypeTipe == socket.IPvX {
		listener, err := net.Listen("tcp6", addr)
		if err != nil {
			closeTCP(tcp4, nil)
			return nil, nil, err
		}
		tcp6 = listener
	}

	return tcp4, tcp6, nil
}

// closeTCP: Closes `tcp4` and `tcp6` if they are open
func closeTCP(tcp4 net.Listener, tcp6 net.Listener) {
	if tcp4 != nil {
		tcp4.Close()
	}
	if tcp6 != nil {
		tcp6.Close()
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
func ipeType(cfg config.Config) socket.IPv {
	if cfg.Address.Is4() {
		return socket.IPv4
	}
	if cfg.Address.Is6() {
		return socket.IPv6
	}
	return socket.IPvX
}

////////////////// HELPERS //////////////////
/////////////////////////////////////////////
