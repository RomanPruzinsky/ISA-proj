package server

import (
	"context"
	"net"
	"net/http"
	"strconv"
	"sync"
	"xpruzir00/isa-proj/src/config"
	"xpruzir00/isa-proj/src/consts/print"
)

// Server: bound UDP and TCP sockets on same address and port
type Server struct {
	UDP net.PacketConn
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

	udp, err := net.ListenPacket("udp"+ypeTipe, addr)
	if err != nil {
		return nil, err
	}

	tcp, err := net.Listen("tcp"+ypeTipe, addr)
	if err != nil {
		udp.Close()
		return nil, err
	}

	print.Err("listening on %s", udp.LocalAddr())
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

	s.UDP.Close()
	s.TCP.Close()

	s.Wg.Wait()
}

/////////////////// MAINS ///////////////////
/////////////////////////////////////////////
////////////////// HELPERS //////////////////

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
