/** This test file was generated with the help of an AI tool (Claude) */

package server

import (
	"encoding/binary"
	"net/netip"
	"slices"
	"testing"
	"xpruzir00/isa-proj/src/consts/limits"
	"xpruzir00/isa-proj/src/consts/qtype"
	"xpruzir00/isa-proj/src/consts/rcode"
	"xpruzir00/isa-proj/src/consts/verdict"
	"xpruzir00/isa-proj/src/helpers"
)

var testClient = netip.MustParseAddrPort("127.0.0.1:1234")

var exampleName = []byte{7, 'e', 'x', 'a', 'm', 'p', 'l', 'e', 3, 'c', 'o', 'm', 0}

var rootOpt = []byte{0, 0, 41, 0x04, 0xd0, 0, 0, 0, 0, 0, 0}

var rootOptVersion1 = []byte{0, 0, 41, 0x04, 0xd0, 0, 1, 0, 0, 0, 0}

var rootOptSmallPayload = []byte{0, 0, 41, 0x02, 0x00, 0, 0, 0, 0, 0, 0}

var exampleRecord = join(exampleName, []byte{0, 1, 0, 1, 0, 0, 0, 60, 0, 4, 1, 2, 3, 4})

// QUESTION_END: Offset after question built from `exampleName`
const QUESTION_END = 12 + 13 + 4

// stepCase: Message stopped at tested step, `parsed` and `arCount` describe its response
type stepCase struct {
	name    string
	message []byte
	parsed  bool
	arCount uint16
}

// header: Builds 12 octet header with `flags2`, `flags3` and counts
func header(flags2 byte, flags3 byte, qd, an, ns, ar uint16) []byte {
	h := []byte{0x12, 0x34, flags2, flags3}
	for _, count := range []uint16{qd, an, ns, ar} {
		h = binary.BigEndian.AppendUint16(h, count)
	}
	return h
}

// question: Builds question with `name`, `qtype` and `qclass`
func question(name []byte, qtype uint16, qclass uint16) []byte {
	q := append([]byte{}, name...)
	q = binary.BigEndian.AppendUint16(q, qtype)
	return binary.BigEndian.AppendUint16(q, qclass)
}

// join: Concatenates `parts` into one message
func join(parts ...[]byte) []byte {
	var out []byte
	for _, part := range parts {
		out = append(out, part...)
	}
	return out
}

// checkDropped: Checks every case in `cases` is dropped without response
func checkDropped(t *testing.T, cases []stepCase) {
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			result := processMessage(nil, test.message, testClient)
			if result.verdict != verdict.DROPPED || result.response != nil {
				t.Errorf("got %s, response %v", result.verdict, result.response)
			}
		})
	}
}

// checkInvalid: Checks every case in `cases` is invalid with `want` and valid response
func checkInvalid(t *testing.T, want rcode.Rcode, cases []stepCase) {
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			result := processMessage(nil, test.message, testClient)
			if result.verdict != verdict.INVALID || result.rcode != want {
				t.Fatalf("got %s %s", result.verdict, result.rcode)
			}
			if result.query.hasQuestion != test.parsed {
				t.Errorf("hasQuestion = %v", result.query.hasQuestion)
			}
			checkResponse(t, test, result, want)
		})
	}
}

// checkResponse: Checks header, question and OPT of `result` response built for `test` with `want`
func checkResponse(t *testing.T, test stepCase, result processedMessageResult, want rcode.Rcode) {
	message := test.message
	response := result.response
	if response[0] != 0x12 || response[1] != 0x34 {
		t.Errorf("ID % x", response[:2])
	}

	// QR = 1, OPCODE + RD copied, AA = TC = 0
	if wantByte := 0x80 | message[2]&0x79&^0x04; response[2] != wantByte {
		t.Errorf("flags2 = %#x, want %#x", response[2], wantByte)
	}
	// RA = 1, AD = Z = 0, CD copied, RCODE
	if wantByte := 0x80 | message[3]&0x10 | byte(want); response[3] != wantByte {
		t.Errorf("flags3 = %#x, want %#x", response[3], wantByte)
	}
	if got := binary.BigEndian.Uint16(response[10:12]); got != test.arCount {
		t.Errorf("ARCOUNT = %d", got)
	}
	for _, offset := range []int{6, 8} {
		if got := binary.BigEndian.Uint16(response[offset : offset+2]); got != 0 {
			t.Errorf("count at %d = %d", offset, got)
		}
	}

	qdCount := binary.BigEndian.Uint16(response[4:6])
	if (qdCount == 1) != test.parsed {
		t.Errorf("QDCOUNT = %d", qdCount)
	}
	optStart := 12
	if test.parsed {
		optStart = QUESTION_END
		if string(response[12:QUESTION_END]) != string(message[12:QUESTION_END]) {
			t.Errorf("question % x", response[12:QUESTION_END])
		}
		wantType := qtype.Type(binary.BigEndian.Uint16(message[QUESTION_END-4:]))
		gotType := qtype.Type(result.query.question.Qtype)
		if result.query.question.Name != "example.com." || gotType != wantType {
			t.Errorf("qname %q, qtype %v", result.query.question.Name, gotType)
		}
	} else if result.query.question.Name != "" || result.query.question.Qtype != 0 {
		t.Errorf("unparsed result has question %v", result.query.question)
	}

	opt := response[optStart:]
	if test.arCount == 0 {
		if len(opt) != 0 {
			t.Errorf("unexpected OPT % x", opt)
		}
		return
	}
	payload := binary.BigEndian.Uint16(opt[3:5])
	if len(opt) != 11 || opt[0] != 0 || opt[2] != 41 || opt[6] != 0 || payload < limits.EDNS_MAX_PAYLOAD {
		t.Errorf("bad OPT % x", opt)
	}
	if rdLength := binary.BigEndian.Uint16(opt[9:11]); rdLength != 0 {
		t.Errorf("OPT has options, RDLENGTH = %d", rdLength)
	}
}

/////////////// ELSE ///////////////
////////////////////////////////////
/////////////// STEP ///////////////

// TestStep1ShortMessage: Message shorter than 12 octets is dropped
func TestStep1ShortMessage(t *testing.T) {
	checkDropped(t, []stepCase{
		{"empty", nil, false, 0},
		{"3 octets", []byte{1, 2, 3}, false, 0},
		{"11 octets", helpers.BytesArrayOfLength(11), false, 0},
	})
}

// TestStep2QrSet: Message passing step 1 with QR = 1 is dropped
func TestStep2QrSet(t *testing.T) {
	validQuestion := question(exampleName, 1, 1)
	checkDropped(t, []stepCase{
		{"QR set", join(header(0x80, 0, 1, 0, 0, 0), validQuestion), false, 0},
		{"QR set, header only", header(0x80, 0, 0, 0, 0, 0), false, 0},
	})
}

// TestStep3Opcode: Message passing step 2 with opcode other than QUERY gets NOTIMP
func TestStep3Opcode(t *testing.T) {
	validQuestion := question(exampleName, 1, 1)
	checkInvalid(t, rcode.NOT_IMP, []stepCase{
		{"IQUERY", join(header(0x09, 0x10, 1, 0, 0, 0), validQuestion), false, 0},
		{"STATUS", join(header(0x10, 0, 1, 0, 0, 0), validQuestion), false, 0},
		{"NOTIFY", join(header(0x26, 0xf0, 1, 0, 0, 0), validQuestion), false, 0},
		{"UPDATE", join(header(0x28, 0, 1, 0, 0, 0), validQuestion), false, 0},
	})
}

// TestStep4QdCount: Message passing step 3 with QDCOUNT other than 1 gets FORMERR
func TestStep4QdCount(t *testing.T) {
	validQuestion := question(exampleName, 1, 1)
	checkInvalid(t, rcode.FORM_ERR, []stepCase{
		{"QDCOUNT 0", header(0, 0, 0, 0, 0, 0), false, 0},
		{"QDCOUNT 2", join(header(0, 0, 2, 0, 0, 0), validQuestion), false, 0},
	})
}

// TestStep5Question: Message passing step 4 with unparsable question gets FORMERR
func TestStep5Question(t *testing.T) {
	label63 := append([]byte{63}, helpers.BytesArrayOfLength(63)...)
	longName := join(label63, label63, label63, label63, []byte{0})
	checkInvalid(t, rcode.FORM_ERR, []stepCase{
		{"label 64", join(header(0, 0, 1, 0, 0, 0), []byte{64}, helpers.BytesArrayOfLength(64), []byte{0, 0, 1, 0, 1}), false, 0},
		{"label 191", join(header(0, 0, 1, 0, 0, 0), []byte{191}, helpers.BytesArrayOfLength(191), []byte{0, 0, 1, 0, 1}), false, 0},
		{"name over 255", join(header(0, 0, 1, 0, 0, 0), question(longName, 1, 1)), false, 0},
		{"pointer in question", join(header(0, 0, 1, 0, 0, 0), []byte{0xc0, 12, 0, 1, 0, 1}), false, 0},
		{"name runs past message", join(header(0, 0, 1, 0, 0, 0), exampleName[:5]), false, 0},
		{"QTYPE runs past message", join(header(0, 0, 1, 0, 0, 0), exampleName, []byte{0, 1}), false, 0},
		{"QCLASS runs past message", join(header(0, 0, 1, 0, 0, 0), exampleName, []byte{0, 1, 0}), false, 0},
		{"header only", slices.Clip(header(0, 0, 1, 0, 0, 0)), false, 0},
		{"label runs past message", slices.Clip(join(header(0, 0, 1, 0, 0, 0), []byte{5, 'a', 'b'})), false, 0},
		{"name without terminator", slices.Clip(join(header(0, 0, 1, 0, 0, 0), []byte{3, 'a', 'b', 'c'})), false, 0},
	})
}

// TestStep6Sections: Message passing step 5 with broken sections or OPT gets FORMERR
func TestStep6Sections(t *testing.T) {
	validQuestion := question(exampleName, 1, 1)
	checkInvalid(t, rcode.FORM_ERR, []stepCase{
		{"record runs past message", join(header(0, 0, 1, 0, 0, 1), validQuestion, []byte{0, 0, 41}), true, 0},
		{"two OPT", join(header(0, 0, 1, 0, 0, 2), validQuestion, rootOpt, rootOpt), true, 0},
		{"OPT in answer", join(header(0, 0, 1, 1, 0, 0), validQuestion, rootOpt), true, 0},
		{"OPT with named owner", join(header(0, 0, 1, 0, 0, 1), validQuestion, exampleName, rootOpt[1:]), true, 0},
	})
}

// TestStep7Class: Message passing step 6 with class other than IN gets NOTIMP
func TestStep7Class(t *testing.T) {
	checkInvalid(t, rcode.NOT_IMP, []stepCase{
		{"class CH", join(header(0x01, 0x10, 1, 0, 0, 1), question(exampleName, 1, 3), rootOpt), true, 1},
		{"class CH, OPT version 1", join(header(0, 0, 1, 0, 0, 1), question(exampleName, 1, 3), rootOptVersion1), true, 1},
		{"class ANY", join(header(0, 0, 1, 0, 0, 0), question(exampleName, 1, 255)), true, 0},
	})
}

// TestStep8Transfer: Message passing step 7 with AXFR or IXFR gets REFUSED
func TestStep8Transfer(t *testing.T) {
	checkInvalid(t, rcode.REFUSED, []stepCase{
		{"AXFR", join(header(0x07, 0xf0, 1, 0, 0, 1), question(exampleName, 252, 1), rootOpt), true, 1},
		{"AXFR, small payload OPT", join(header(0, 0, 1, 0, 0, 1), question(exampleName, 252, 1), rootOptSmallPayload), true, 1},
		{"IXFR", join(header(0, 0, 1, 0, 0, 0), question(exampleName, 251, 1)), true, 0},
	})
}

// TestStep9Routing: Message passing step 8 is not rejected as invalid
func TestStep9Routing(t *testing.T) {
	tests := []stepCase{
		{"plain A query", join(header(0x01, 0, 1, 0, 0, 0), question(exampleName, 1, 1)), false, 0},
		{"A query with OPT", join(header(0x01, 0x20, 1, 0, 0, 1), question(exampleName, 1, 1), rootOpt), false, 0},
		{"TC, AA, RA, AD, Z set", join(header(0x07, 0xf0, 1, 0, 0, 0), question(exampleName, 1, 1)), false, 0},
		{"answer record", join(header(0, 0, 1, 1, 0, 0), question(exampleName, 1, 1), exampleRecord), false, 0},
		{"authority record", join(header(0, 0, 1, 0, 1, 0), question(exampleName, 1, 1), exampleRecord), false, 0},
		{"additional record and OPT", join(header(0, 0, 1, 0, 0, 2), question(exampleName, 1, 1), exampleRecord, rootOpt), false, 0},
		{"OPT version 1", join(header(0, 0, 1, 0, 0, 1), question(exampleName, 1, 1), rootOptVersion1), false, 0},
		{"pointer in record owner", join(header(0, 0, 1, 1, 0, 0), question(exampleName, 1, 1), []byte{0xc0, 12, 0, 1, 0, 1, 0, 0, 0, 0, 0, 0}), false, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := processMessage(newTestServer(t, "http://127.0.0.1:1"), test.message, testClient)
			if result.verdict == verdict.INVALID {
				t.Errorf("got %s %s", result.verdict, result.rcode)
			}
		})
	}
}

/////////////// STEP ///////////////
////////////////////////////////////
