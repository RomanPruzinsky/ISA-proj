package server

import (
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/netip"
	"time"
	"xpruzir00/isa-proj/src/consts/limits"
	"xpruzir00/isa-proj/src/consts/types"
)

//////////////////////////////////////
/////////////// PUBLIC ///////////////

func ListenUDP(s *Server) {
	content := types.BytesArrayOfLength(limits.UdpMessageLen)

	for {
		n, addr, err := s.UDP.ReadFrom(content)
		if err == nil || n > 0 {
			message := types.BytesArrayOfLength(n)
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
	castedAddr, ok := addr.(*net.UDPAddr)
	if !ok {
		return
	}
	client := normalizeClient(castedAddr.AddrPort())

	response := processMessage(s, message, client)
	if response == nil {
		return
	}
	s.UDP.WriteTo(response, addr)
}

func processTCP(s *Server, conn net.Conn) {
	defer conn.Close()
	castedAddr, ok := conn.RemoteAddr().(*net.TCPAddr)
	if !ok {
		return
	}
	client := normalizeClient(castedAddr.AddrPort())

	for {
		conn.SetReadDeadline(time.Now().Add(limits.TcpIdleTimeoutSeconds * time.Second))
		var length uint16
		if err := binary.Read(conn, binary.BigEndian, &length); err != nil {
			return
		}

		message := types.BytesArrayOfLength(int(length))
		if _, err := io.ReadFull(conn, message); err != nil {
			return
		}

		processed := processMessage(s, message, client)
		if processed == nil {
			return
		}
		processedLen := len(processed)

		result := types.BytesArrayOfLength(2 + processedLen)
		binary.BigEndian.PutUint16(result, uint16(processedLen))
		copy(result[2:], processed)
		conn.Write(result)
	}
}

// normalizeClient: Returns `addr` with specific final IPvX address + port
func normalizeClient(addr netip.AddrPort) netip.AddrPort {
	return netip.AddrPortFrom(addr.Addr().Unmap(), addr.Port())
}

func processMessage(s *Server, message []byte, client netip.AddrPort) []byte {

}

////////////// PRIVATE ///////////////
//////////////////////////////////////
