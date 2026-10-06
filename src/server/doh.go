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

// forwardQuery: Sends `message` with parsed `question` to upstream, `SERVFAIL` when it fails
func forwardQuery(
	s *Server,
	originalMessage []byte,
	question dns.Question,
	hasOpt bool,
) processedMessageResult {
	servfail := func() processedMessageResult {
		return makeParsedResult(originalMessage, verdict.FORWARDED, rcode.SERV_FAIL, question, hasOpt)
	}

	newMessage := make([]byte, len(originalMessage))
	copy(newMessage, originalMessage)

	originalId := helpers.Uint16At(originalMessage, 0)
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

	responseBody, err := io.ReadAll(io.LimitReader(response.Body, limits.MaxMessageOctets+1))
	if err != nil {
		return servfail()
	}

	if !isValidResponse(responseBody, question) {
		return servfail()
	}

	binary.BigEndian.PutUint16(responseBody, originalId)

	result := makeParsedResult(
		originalMessage,
		verdict.FORWARDED,
		rcode.Rcode(responseBody[3]&0b0000_1111),
		question,
		hasOpt,
	)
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
	if !(limits.MinMessageOctets <= bodyLength && bodyLength <= limits.MaxMessageOctets) {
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
