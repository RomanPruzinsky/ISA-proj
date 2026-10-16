package logger

import (
	"net/netip"
	"strings"
	"sync"
	"time"
	"xpruzir00/isa-proj/src/consts/print"
	"xpruzir00/isa-proj/src/consts/qtype"
	"xpruzir00/isa-proj/src/consts/rcode"
	"xpruzir00/isa-proj/src/consts/verdict"
)

////////////////////////////////////
////////////// PUBLIC //////////////

func Log(
	client netip.AddrPort,
	qname string,
	qType qtype.Type,
	verdict verdict.Verdict,
	rc rcode.Rcode,
) {
	logOutput(client.String(), escapeName(qname), qtype.TypeToString(qType), verdict, rc.String())
}

func LogInvalid(client netip.AddrPort, rc rcode.Rcode) {
	logOutput(client.String(), "-", "-", verdict.INVALID, rc.String())
}

func LogDropped(client netip.AddrPort) {
	logOutput(client.String(), "-", "-", verdict.DROPPED, "-")
}

////////////// PUBLIC //////////////
////////////////////////////////////
///////////// PRIVATE //////////////

var mutex sync.Mutex

var nameEscaper = strings.NewReplacer(`\ `, `\032`, `\'`, `'`, `$`, `\$`)

// escapeName: Returns lowercased `name` with escapes
func escapeName(name string) string {
	return nameEscaper.Replace(strings.ToLower(name))
}

func logOutput(
	client string,
	qname string,
	qtype string,
	verdict verdict.Verdict,
	rcode string,
) {
	now := time.Now().Format("2006-01-02T15:04:05-07:00")

	mutex.Lock()
	print.Out("%s %s %s %s %s %s", now, client, qname, qtype, verdict, rcode)
	mutex.Unlock()
}

///////////// PRIVATE //////////////
////////////////////////////////////
