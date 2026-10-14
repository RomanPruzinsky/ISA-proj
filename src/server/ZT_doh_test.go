/** This test file was generated with the help of an AI tool (Claude) */

package server

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"sync/atomic"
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

// NO_UPSTREAM: Upstream refusing every connection
const NO_UPSTREAM = "http://127.0.0.1:1"

// testConfig: Config forwarding to `upstream` with empty zones and blocklist
func testConfig(t *testing.T, upstream string) config.Config {
	t.Helper()
	parsed, err := url.Parse(upstream)
	if err != nil {
		t.Fatal(err)
	}
	return config.Config{
		Upstream:  parsed,
		Zones:     trie.New[zone.Zone](),
		Blocklist: trie.New[struct{}](),
		Timeout:   2 * time.Second,
	}
}

// serverOf: Builds server without sockets from `cfg`
func serverOf(cfg config.Config) *Server {
	return &Server{txetnoc: context.Background(), gifnoc: cfg, httpLauncher: newHttpLauncher(cfg)}
}

// newTestServer: Builds server without sockets forwarding to `upstream`
func newTestServer(t *testing.T, upstream string) *Server {
	t.Helper()
	return serverOf(testConfig(t, upstream))
}

// echoHandler: Answers every query with itself with QR and RA set after `delay`, counts requests in `count`
func echoHandler(delay time.Duration, count *atomic.Int32) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if count != nil {
			count.Add(1)
		}
		body, _ := io.ReadAll(r.Body)
		select {
		case <-time.After(delay):
		case <-r.Context().Done():
			return
		}
		if len(body) > 3 {
			body[2] |= 0x80
			body[3] |= 0x80
		}
		w.Header().Set(limits.HEADER_CONTENTTYPE, limits.MEDIATYPE_DNSMESSAGE)
		w.Write(body)
	}
}

// echoUpstream: Starts HTTP/1.1 upstream with `echoHandler`
func echoUpstream(t *testing.T, delay time.Duration, count *atomic.Int32) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(echoHandler(delay, count))
	t.Cleanup(server.Close)
	return server
}

// checkServfail: Checks `message` sent through `s` is forwarded SERVFAIL, returns how long it took
func checkServfail(t *testing.T, s *Server, message []byte) time.Duration {
	t.Helper()
	start := time.Now()
	result := processMessage(s, message, testClient)
	if result.verdict != verdict.FORWARDED || result.rcode != rcode.SERV_FAIL {
		t.Errorf("got %s %s", result.verdict, result.rcode)
	}
	return time.Since(start)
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

			checkServfail(t, newTestServer(t, upstream.URL), query())
		})
	}
}

// TestForwardPostHeaders: Query is sent to `-u` URL as POST with `application/dns-message` headers
func TestForwardPostHeaders(t *testing.T) {
	var method, contentType, accept, path string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method = r.Method
		contentType = r.Header.Get(limits.HEADER_CONTENTTYPE)
		accept = r.Header.Get(limits.HEADER_ACCEPT)
		path = r.URL.Path
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(upstream.Close)

	processMessage(newTestServer(t, upstream.URL+"/dns-query"), query(), testClient)

	if method != http.MethodPost || path != "/dns-query" {
		t.Errorf("got %s %s", method, path)
	}
	if contentType != limits.MEDIATYPE_DNSMESSAGE || accept != limits.MEDIATYPE_DNSMESSAGE {
		t.Errorf("Content-Type %q, Accept %q", contentType, accept)
	}
}

// TestForwardQueryUnchanged: Upstream gets query unchanged except for ID
func TestForwardQueryUnchanged(t *testing.T) {
	var received []byte
	upstream := fakeUpstream(t, http.StatusInternalServerError, nil, &received)
	message := join(header(0x01, 0x10, 1, 0, 0, 1), question(exampleName, 1, 1), rootOpt)

	processMessage(newTestServer(t, upstream.URL), message, testClient)

	if !bytes.Equal(received[2:], message[2:]) {
		t.Errorf("query changed:\n% x\n% x", received, message)
	}
}

// TestForwardResponseUnchanged: Any 2xx upstream message is relayed unchanged except for ID, whatever its RCODE
func TestForwardResponseUnchanged(t *testing.T) {
	body := join(header(0x85, 0x83, 1, 1, 0, 1), question(exampleName, 1, 1), exampleRecord, rootOpt)
	body[0], body[1] = 0xab, 0xcd

	for _, status := range []int{http.StatusOK, http.StatusNonAuthoritativeInfo} {
		upstream := fakeUpstream(t, status, body, nil)

		result := processMessage(newTestServer(t, upstream.URL), query(), testClient)

		if result.verdict != verdict.FORWARDED || result.rcode != rcode.NX_DOMAIN {
			t.Errorf("status %d: got %s %s", status, result.verdict, result.rcode)
		}
		if !bytes.Equal(result.response, join([]byte{0x12, 0x34}, body[2:])) {
			t.Errorf("status %d: response changed: % x", status, result.response)
		}
	}
}

// TestForwardSameIdTwoClients: Two queries with same ID at once each get own response with client's ID
func TestForwardSameIdTwoClients(t *testing.T) {
	upstream := echoUpstream(t, 200*time.Millisecond, nil)
	s := newTestServer(t, upstream.URL)
	questions := [][]byte{
		question([]byte{1, 'a', 3, 'c', 'o', 'm', 0}, 1, 1),
		question([]byte{1, 'b', 3, 'c', 'o', 'm', 0}, 1, 1),
	}

	var wg sync.WaitGroup
	responses := make([][]byte, len(questions))
	for i, own := range questions {
		wg.Go(func() {
			responses[i] = processMessage(s, join(header(0x01, 0, 1, 0, 0, 0), own), testClient).response
		})
	}
	wg.Wait()

	for i, own := range questions {
		if len(responses[i]) < 12 || responses[i][0] != 0x12 || responses[i][1] != 0x34 {
			t.Fatalf("client %d: bad response % x", i, responses[i])
		}
		if !bytes.HasPrefix(responses[i][12:], own) {
			t.Errorf("client %d got other question % x", i, responses[i][12:])
		}
	}
}

// TestForwardServfailWhenKnown: Closed port, unresolvable host, TLS failure, shutdown and timeout give SERVFAIL as soon as known
func TestForwardServfailWhenKnown(t *testing.T) {
	t.Run("port closed", func(t *testing.T) {
		checkServfail(t, newTestServer(t, NO_UPSTREAM), query())
	})

	t.Run("hostname does not resolve", func(t *testing.T) {
		checkServfail(t, newTestServer(t, "http://nonexistent.invalid/dns-query"), query())
	})

	t.Run("TLS handshake fails", func(t *testing.T) {
		upstream := httptest.NewTLSServer(echoHandler(0, nil))
		t.Cleanup(upstream.Close)
		checkServfail(t, newTestServer(t, upstream.URL), query())
	})

	t.Run("shutting down", func(t *testing.T) {
		s := newTestServer(t, echoUpstream(t, 5*time.Second, nil).URL)
		ctx, cancel := context.WithCancel(context.Background())
		s.txetnoc = ctx
		time.AfterFunc(200*time.Millisecond, cancel)

		if elapsed := checkServfail(t, s, query()); elapsed > time.Second {
			t.Errorf("SERVFAIL after %v", elapsed)
		}
	})

	t.Run("timeout", func(t *testing.T) {
		cfg := testConfig(t, echoUpstream(t, 5*time.Second, nil).URL)
		cfg.Timeout = time.Second

		elapsed := checkServfail(t, serverOf(cfg), query())
		if elapsed < time.Second || elapsed > 2*time.Second {
			t.Errorf("SERVFAIL after %v, want after 1s", elapsed)
		}
	})
}

// TestForwardRedirectNotFollowed: Redirecting upstream gives SERVFAIL and redirect target gets nothing
func TestForwardRedirectNotFollowed(t *testing.T) {
	var targetHits atomic.Int32
	target := echoUpstream(t, 0, &targetHits)
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusTemporaryRedirect)
	}))
	t.Cleanup(redirect.Close)

	checkServfail(t, newTestServer(t, redirect.URL), query())

	if targetHits.Load() != 0 {
		t.Errorf("redirect was followed")
	}
}

// TestForwardTlsVerification: Untrusted certificate gives SERVFAIL unless `--insecure`
func TestForwardTlsVerification(t *testing.T) {
	upstream := httptest.NewTLSServer(echoHandler(0, nil))
	t.Cleanup(upstream.Close)

	checkServfail(t, newTestServer(t, upstream.URL), query())

	cfg := testConfig(t, upstream.URL)
	cfg.Insecure = true
	result := processMessage(serverOf(cfg), query(), testClient)
	if result.verdict != verdict.FORWARDED || result.rcode != rcode.NO_ERROR {
		t.Errorf("--insecure: got %s %s", result.verdict, result.rcode)
	}
}

// TestForwardHttp11Only: Upstream offering only HTTP/1.1, plain and over TLS, works
func TestForwardHttp11Only(t *testing.T) {
	var protocol atomic.Int32
	handler := func(w http.ResponseWriter, r *http.Request) {
		protocol.Store(int32(r.ProtoMajor))
		echoHandler(0, nil)(w, r)
	}
	plain := httptest.NewServer(http.HandlerFunc(handler))
	t.Cleanup(plain.Close)
	secure := httptest.NewTLSServer(http.HandlerFunc(handler))
	t.Cleanup(secure.Close)

	for _, upstream := range []string{plain.URL, secure.URL} {
		cfg := testConfig(t, upstream)
		cfg.Insecure = true

		result := processMessage(serverOf(cfg), query(), testClient)

		if result.rcode != rcode.NO_ERROR || protocol.Load() != 1 {
			t.Errorf("%s: got %s over HTTP/%d", upstream, result.rcode, protocol.Load())
		}
	}
}

// TestForwardParallel: 64 queries to slow upstream are forwarded at once
func TestForwardParallel(t *testing.T) {
	s := newTestServer(t, echoUpstream(t, time.Second, nil).URL)

	var wg sync.WaitGroup
	var failed atomic.Int32
	start := time.Now()
	for range 64 {
		wg.Go(func() {
			if processMessage(s, query(), testClient).rcode != rcode.NO_ERROR {
				failed.Add(1)
			}
		})
	}
	wg.Wait()

	if elapsed := time.Since(start); elapsed > 1900*time.Millisecond {
		t.Errorf("64 queries took %v, want about 1s", elapsed)
	}
	if failed.Load() != 0 {
		t.Errorf("%d queries failed", failed.Load())
	}
}

// TestForwardOneRequestPerQuery: Every forwarded query makes exactly one upstream request, no caching
func TestForwardOneRequestPerQuery(t *testing.T) {
	var requests atomic.Int32
	s := newTestServer(t, echoUpstream(t, 0, &requests).URL)

	for range 3 {
		processMessage(s, query(), testClient)
	}

	if requests.Load() != 3 {
		t.Errorf("3 queries made %d requests", requests.Load())
	}
}
