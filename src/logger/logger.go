package logger

import (
	"fmt"
	"net/netip"
	"os"
	"sync"
	"time"
	"xpruzir00/isa-proj/src/consts/qtype"
	"xpruzir00/isa-proj/src/consts/rcode"
	"xpruzir00/isa-proj/src/consts/verdict"

	"github.com/miekg/dns"
)

////////////////////////////////////
////////////// PUBLIC //////////////

func Log(
	client netip.AddrPort,
	// TODO: List<String>
	qname string,
	qtype qtype.Type,
	verdict verdict.Verdict,
	rc rcode.Rcode,
) {
	logOutput(client.String(), qname, dns.Type(qtype).String(), verdict, rc.String())
}

func LogDropped(client netip.AddrPort) {
	logOutput(client.String(), "-", "-", verdict.DROPPED, "-")
}

////////////// PUBLIC //////////////
////////////////////////////////////
///////////// PRIVATE //////////////

var mutex sync.Mutex

func logOutput(
	client string,
	qname string,
	qtype string,
	verdict verdict.Verdict,
	rcode string,
) {
	now := time.Now().Format("2006-01-02T15:04:05-07:00")

	msg := fmt.Sprintf("%s %s %s %s %s %s\n",
		now, client, qname, qtype, verdict, rcode)

	mutex.Lock()
	os.Stdout.WriteString(msg)
	mutex.Unlock()
}

///////////// PRIVATE //////////////
////////////////////////////////////
