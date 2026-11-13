package server

import (
	"bytes"
	"context"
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

	"golang.org/x/net/ipv4"
	"golang.org/x/net/ipv6"
)

//////////////////////////////////////
/////////////// PUBLIC ///////////////

// ListenUDP: Starts listening goroutine on each open UDP socket
func ListenUDP(s *Server) {
	if s.UDP4 != nil {
		go listenUDP4(s, s.UDP4)
	}
	if s.UDP6 != nil {
		go listenUDP6(s, s.UDP6)
	}
}

// listenUDP4: Listens on IPv4 UDP socket `pc` and does all processing + response
func listenUDP4(s *Server, pc *ipv4.PacketConn) {
	content := helpers.BytesArrayOfLength(limits.MAX_MESSAGE_OCTETS)

	for s.udpOn.Load() {
		n, cm, addr, err := pc.ReadFrom(content)
		if errors.Is(err, net.ErrClosed) {
			return
		}
		if err != nil {
			continue
		}

		message := bytes.Clone(content[:n])
		s.Wg.Go(func() {
			processUDP(s, message, addr, func(response []byte) {
				pc.WriteTo(response, &ipv4.ControlMessage{Src: cm.Dst}, addr)
			})
		})
	}
}

// listenUDP6: Listens on IPv6 UDP socket `pc` and does all processing + response
func listenUDP6(s *Server, pc *ipv6.PacketConn) {
	content := helpers.BytesArrayOfLength(limits.MAX_MESSAGE_OCTETS)

	for s.udpOn.Load() {
		n, cm, addr, err := pc.ReadFrom(content)
		if errors.Is(err, net.ErrClosed) {
			return
		}
		if err != nil {
			continue
		}

		message := bytes.Clone(content[:n])
		s.Wg.Go(func() {
			processUDP(s, message, addr, func(response []byte) {
				pc.WriteTo(response, &ipv6.ControlMessage{Src: cm.Dst}, addr)
			})
		})
	}
}

// ListenTCP: Starts listening goroutine on each open TCP socket
func ListenTCP(s *Server) {
	if s.TCP4 != nil {
		go listenTCP(s, s.TCP4)
	}
	if s.TCP6 != nil {
		go listenTCP(s, s.TCP6)
	}
}

// listenTCP: Accepts connections on `listener`, each is processed in own goroutine
func listenTCP(s *Server, listener net.Listener) {
	for s.tcpOn.Load() {
		conn, err := listener.Accept()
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

// processUDP: Processes message over UDP, sends response using `send` and then logs it
func processUDP(s *Server, message []byte, addr net.Addr, send func([]byte)) {
	castedAddr, ok := addr.(*net.UDPAddr)
	if !ok {
		return
	}
	client := normalizeClient(castedAddr.AddrPort())

	processed := processMessage(s, message)
	if processed.response != nil {
		response := processed.response
		if len(response) > udpLimitted(processed.query.udpSize) {
			response = headerOnlyResponse(response, processed.query.hasOpt)
		}
		send(response)
	}
	logResult(client, processed)
}

// processTCP: Processes message over TCP
func processTCP(s *Server, conn net.Conn) {
	defer conn.Close()
	stop := context.AfterFunc(s.txetnoc, func() { conn.SetReadDeadline(time.Now()) })
	defer stop()
	castedAddr, ok := conn.RemoteAddr().(*net.TCPAddr)
	if !ok {
		return
	}
	client := normalizeClient(castedAddr.AddrPort())

	for {
		conn.SetReadDeadline(time.Now().Add(limits.TCP_IDLE_TIMEOUT_SECONDS * time.Second))
		if s.txetnoc.Err() != nil {
			return
		}
		var length uint16
		if err := binary.Read(conn, binary.BigEndian, &length); err != nil {
			return
		}

		message := helpers.BytesArrayOfLength(int(length))
		if _, err := io.ReadFull(conn, message); err != nil {
			return
		}

		processed := processMessage(s, message)
		if processed.response == nil {
			logResult(client, processed)
			return
		}
		processedLen := len(processed.response)

		result := helpers.BytesArrayOfLength(2 + processedLen)
		binary.BigEndian.PutUint16(result, uint16(processedLen))
		copy(result[2:], processed.response)
		conn.Write(result)
		logResult(client, processed)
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

// normalizeClient: Returns `addr` as plain IPv4 or IPv6 without zone + port
func normalizeClient(addr netip.AddrPort) netip.AddrPort {
	return netip.AddrPortFrom(addr.Addr().Unmap().WithZone(""), addr.Port())
}

////////////// PRIVATE ///////////////
//////////////////////////////////////
