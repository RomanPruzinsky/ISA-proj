package server

import (
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/netip"
	"time"
	"xpruzir00/isa-proj/src/consts/limits"
	"xpruzir00/isa-proj/src/consts/qtype"
	"xpruzir00/isa-proj/src/consts/verdict"
	"xpruzir00/isa-proj/src/helpers"
	"xpruzir00/isa-proj/src/logger"
)

//////////////////////////////////////
/////////////// PUBLIC ///////////////

// ListenUDP: Starts listening goroutine on each UDP socket
func ListenUDP(s *Server) {
	for _, pc := range s.UDP {
		go listenUDPSocket(s, pc)
	}
}

// listenUDPSocket: Listens on UDP socket `pc` and does all procressing + response
func listenUDPSocket(s *Server, pc net.PacketConn) {
	content := helpers.BytesArrayOfLength(limits.MAX_MESSAGE_OCTETS)

	for s.udpOn {
		n, addr, err := pc.ReadFrom(content)
		if err == nil || n > 0 {
			message := helpers.BytesArrayOfLength(n)
			copy(message, content[:n])
			s.Wg.Go(func() { processUDP(s, pc, message, addr) })
		}
		if err != nil && errors.Is(err, net.ErrClosed) {
			return
		}
	}
}

// ListenTCP: Listens on TCP and does all procressing + response
func ListenTCP(s *Server) {
	for s.tcpOn {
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

// processUDP: Processes message over UDP and answers from socket `pc`
func processUDP(s *Server, pc net.PacketConn, message []byte, addr net.Addr) {
	castedAddr, ok := addr.(*net.UDPAddr)
	if !ok {
		return
	}
	client := normalizeClient(castedAddr.AddrPort())

	processed := processMessage(s, message, client)
	logResult(client, processed)
	if processed.response == nil {
		return
	}

	response := processed.response
	if len(response) > udpLimitted(processed.query.udpSize) {
		response = headerOnlyResponse(response, processed.query.hasOpt)
		if response == nil {
			return
		}
	}
	pc.WriteTo(response, addr)
}

// processTCP: Processes message over TCP
func processTCP(s *Server, conn net.Conn) {
	defer conn.Close()
	castedAddr, ok := conn.RemoteAddr().(*net.TCPAddr)
	if !ok {
		return
	}
	client := normalizeClient(castedAddr.AddrPort())

	for {
		conn.SetReadDeadline(time.Now().Add(limits.TCP_IDLE_TIMEOUT_SECONDS * time.Second))
		var length uint16
		if err := binary.Read(conn, binary.BigEndian, &length); err != nil {
			return
		}

		message := helpers.BytesArrayOfLength(int(length))
		if _, err := io.ReadFull(conn, message); err != nil {
			return
		}

		processed := processMessage(s, message, client)
		logResult(client, processed)
		if processed.response == nil {
			return
		}
		processedLen := len(processed.response)

		result := helpers.BytesArrayOfLength(2 + processedLen)
		binary.BigEndian.PutUint16(result, uint16(processedLen))
		copy(result[2:], processed.response)
		conn.Write(result)
	}
}

// logResult: Logs `processed` of message from `client`
func logResult(client netip.AddrPort, processed processedMessageResult) {
	if processed.verdict == verdict.DROPPED {
		logger.LogDropped(client)
		return
	}
	if !processed.query.hasQuestion {
		logger.LogInvalid(client, processed.rcode)
		return
	}
	question := processed.query.question
	logger.Log(
		client,
		question.Name,
		qtype.Type(question.Qtype),
		processed.verdict,
		processed.rcode,
	)
}

// normalizeClient: Returns `ader` with specific final IPvX address + port
func normalizeClient(addr netip.AddrPort) netip.AddrPort {
	return netip.AddrPortFrom(addr.Addr().Unmap(), addr.Port())
}

////////////// PRIVATE ///////////////
//////////////////////////////////////
