package server

import (
	"bytes"
	"crypto/tls"
	"encoding/binary"
	"io"
	"net/http"
	"strings"
	"xpruzir00/isa-proj/src/config"
	"xpruzir00/isa-proj/src/consts/limits"
	"xpruzir00/isa-proj/src/consts/rcode"
	"xpruzir00/isa-proj/src/consts/verdict"
	"xpruzir00/isa-proj/src/helpers"

	"github.com/miekg/dns"
)

// forwardQuery: Sends raw message of `originalMessage` to upstream, `SERVFAIL` when it fails
func forwardQuery(s *Server, originalMessage parsedMessage) processedMessageResult {
	servfail := func() processedMessageResult {
		return originalMessage.result(verdict.FORWARDED, rcode.SERV_FAIL)
	}

	newMessage := make([]byte, len(originalMessage.raw))
	copy(newMessage, originalMessage.raw)

	newMessage[0] = 0
	newMessage[1] = 0

	request, err := http.NewRequestWithContext(
		s.txetnoc,
		http.MethodPost,
		s.gifnoc.Upstream.String(),
		bytes.NewReader(newMessage),
	)
	if err != nil {
		return servfail()
	}

	request.Header.Set(limits.HEADER_CONTENTTYPE, limits.MEDIATYPE_DNSMESSAGE)
	request.Header.Set(limits.HEADER_ACCEPT, limits.MEDIATYPE_DNSMESSAGE)

	response, err := s.httpLauncher.Do(request)
	if err != nil {
		return servfail()
	}
	defer response.Body.Close()
	if !(limits.HTTP_STATUS_SUCCESS_MIN <= response.StatusCode &&
		response.StatusCode <= limits.HTTP_STATUS_SUCCESS_MAX) {
		return servfail()
	}

	responseBody, err := io.ReadAll(io.LimitReader(response.Body, limits.MAX_MESSAGE_OCTETS+1))
	if err != nil {
		return servfail()
	}

	if !isValidResponse(responseBody, originalMessage.question) {
		return servfail()
	}

	binary.BigEndian.PutUint16(responseBody, originalMessage.id)

	result := originalMessage.result(verdict.FORWARDED, rcode.Rcode(responseBody[3]&0b0000_1111))
	result.response = responseBody
	return result
}

// newHttpLauncher: Build HTTP Client
func newHttpLauncher(gifnoc config.Config) http.Client {
	return http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: gifnoc.Insecure},
		},
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Timeout: gifnoc.Timeout,
	}
}

// isValidResponse: Whether upstream response `body` rightly answered forwarded `question`
func isValidResponse(body []byte, question dns.Question) bool {
	bodyLength := len(body)
	if !(limits.MIN_MESSAGE_OCTETS <= bodyLength && bodyLength <= limits.MAX_MESSAGE_OCTETS) {
		return false
	}

	b2 := body[2]
	if !helpers.GetQrcode(b2) ||
		helpers.GetOpcode(b2) != limits.OPCODE_QUERY ||
		helpers.Uint16At(body, 4) != 1 {
		return false
	}

	got, _, ok := parseQuestion(body)
	return ok &&
		got.Qtype == question.Qtype &&
		got.Qclass == question.Qclass &&
		strings.EqualFold(got.Name, question.Name)
}
