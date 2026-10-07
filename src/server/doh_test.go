/** This test file was generated with the help of an AI tool (Claude) */

package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
	"xpruzir00/isa-proj/src/config"
	"xpruzir00/isa-proj/src/config/zone"
	"xpruzir00/isa-proj/src/consts/limits"
	"xpruzir00/isa-proj/src/consts/rcode"
	"xpruzir00/isa-proj/src/consts/verdict"
	"xpruzir00/isa-proj/src/helpers"
	"xpruzir00/isa-proj/src/trie"
)

// newTestServer: Builds server without sockets forwarding to `upstream`
func newTestServer(t *testing.T, upstream string) *Server {
	t.Helper()
	parsed, err := url.Parse(upstream)
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		Upstream:  parsed,
		Zones:     trie.New[zone.Zone](),
		Blocklist: trie.New[struct{}](),
		Timeout:   2 * time.Second,
	}
	return &Server{txetnoc: context.Background(), gifnoc: cfg, httpLauncher: newHttpLauncher(cfg)}
}

// fakeUpstream: Starts upstream answering with `status` and `body`, records `received` request
func fakeUpstream(t *testing.T, status int, body []byte, received *[]byte) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if received != nil {
			buffer := helpers.BytesArrayOfLength(limits.MAX_MESSAGE_OCTETS)
			n, _ := r.Body.Read(buffer)
			*received = buffer[:n]
		}
		w.Header().Set(limits.HEADER_CONTENTTYPE, limits.MEDIATYPE_DNSMESSAGE)
		w.WriteHeader(status)
		w.Write(body)
	}))
	t.Cleanup(server.Close)
	return server
}

// query: Plain A query for `exampleName` with ID 0x1234
func query() []byte {
	return join(header(0x01, 0, 1, 0, 0, 0), question(exampleName, 1, 1))
}

// answer: Response for `exampleName` with ID 0 and `rcodeBits`
func answer(rcodeBits byte, name []byte) []byte {
	return join(
		[]byte{0, 0, 0x81, 0x80 | rcodeBits, 0, 1, 0, 0, 0, 0, 0, 0},
		question(name, 1, 1),
	)
}

// TestForwardSuccess: Upstream answer is relayed with client ID and upstream RCODE
func TestForwardSuccess(t *testing.T) {
	var received []byte
	upstream := fakeUpstream(t, http.StatusOK, answer(3, exampleName), &received)

	result := processMessage(newTestServer(t, upstream.URL), query(), testClient)

	if result.verdict != verdict.FORWARDED || result.rcode != rcode.NX_DOMAIN {
		t.Fatalf("got %s %s", result.verdict, result.rcode)
	}
	if result.response[0] != 0x12 || result.response[1] != 0x34 {
		t.Errorf("client ID not restored: % x", result.response[:2])
	}
	if len(received) < 2 || received[0] != 0 || received[1] != 0 {
		t.Errorf("upstream ID not zero: % x", received)
	}
}

// TestForwardQnameCaseInsensitive: Upstream changing case of QNAME is accepted
func TestForwardQnameCaseInsensitive(t *testing.T) {
	upperName := []byte{7, 'E', 'X', 'A', 'M', 'P', 'L', 'E', 3, 'C', 'O', 'M', 0}
	upstream := fakeUpstream(t, http.StatusOK, answer(0, upperName), nil)

	result := processMessage(newTestServer(t, upstream.URL), query(), testClient)

	if result.rcode != rcode.NO_ERROR {
		t.Errorf("got %s", result.rcode)
	}
}

// TestForwardServfail: Any upstream failure gives forwarded SERVFAIL
func TestForwardServfail(t *testing.T) {
	otherName := []byte{5, 'o', 't', 'h', 'e', 'r', 3, 'c', 'o', 'm', 0}
	tests := []struct {
		name   string
		status int
		body   []byte
	}{
		{"500", http.StatusInternalServerError, answer(0, exampleName)},
		{"redirect", http.StatusFound, nil},
		{"short body", http.StatusOK, []byte{1, 2, 3}},
		{"query instead of response", http.StatusOK, query()},
		{"other question", http.StatusOK, answer(0, otherName)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			upstream := fakeUpstream(t, test.status, test.body, nil)

			result := processMessage(newTestServer(t, upstream.URL), query(), testClient)

			if result.verdict != verdict.FORWARDED || result.rcode != rcode.SERV_FAIL {
				t.Errorf("got %s %s", result.verdict, result.rcode)
			}
		})
	}
}

// TestForwardUnreachable: Closed upstream port gives forwarded SERVFAIL
func TestForwardUnreachable(t *testing.T) {
	result := processMessage(newTestServer(t, "http://127.0.0.1:1"), query(), testClient)

	if result.verdict != verdict.FORWARDED || result.rcode != rcode.SERV_FAIL {
		t.Errorf("got %s %s", result.verdict, result.rcode)
	}
}
