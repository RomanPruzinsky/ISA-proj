package server

import (
	"errors"
	"net"
	"xpruzir00/isa-proj/src/consts/limits"
)

//////////////////////////////////////
/////////////// PUBLIC ///////////////

func ListenUDP(s *Server) {
	content := make([]byte, limits.UdpMessageLen)

	for {
		n, addr, err := s.UDP.ReadFrom(content)
		if err == nil || n > 0 {
			message := make([]byte, n)
			copy(message, content[:n])
			s.Wg.Go(func() { processUDP(s, message, addr) })
		}
		if err != nil && errors.Is(err, net.ErrClosed) {
			return
		}
	}
}

func ListenTCP(s *Server) {
	for {
		conn, err := s.TCP.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}
			continue
		}
		s.Wg.Go(func() { processTCP(s, conn) })
	}
}

/////////////// PUBLIC ///////////////
//////////////////////////////////////
////////////// PRIVATE ///////////////

func processUDP(s *Server, message []byte, addr net.Addr) {

}

func processTCP(s *Server, conn net.Conn) {

}

////////////// PRIVATE ///////////////
//////////////////////////////////////
