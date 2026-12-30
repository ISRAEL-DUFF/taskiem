package api

import (
	"context"
	"regexp"
	"strings"
	"time"
)

// voiceOwn is a voice command said in people's own words, as the chat's
// own command (VT3).
type voiceOwn struct {
	words, kind, action string
	amount              int64
	rd                  voiceReading
	// tap: shown first, never recorded at once.
	tap       bool
	dayPhrase string
	on        time.Time
}

// voiceInvoicePaid is an invoice said to be paid.
var voiceInvoicePaid = regexp.MustCompile(`(?i)\binvoice\b.*\b(?:has|have|don|just|already)\s+(?:been\s+)?(?:paid|pay|settled?|cleared?)\b`)

// voiceEveryday reads words said in people's own way (chat_everyday.go):
// a whole sentence of a known shape first; then, where nothing else reads
// it, or reads a different record in it, by its parts, which always waits
// for a tap. kind, action and rd are what the words came to as they were
// said. False when they are to be read as said.
func (s *Server) voiceEveryday(ctx context.Context, j voiceJob, ch chatChannel, addr, heard, kind, action string, rd voiceReading) (voiceOwn, bool) {
	if voiceNoteLead.MatchString(j.words) || j.forwarded {
		return voiceOwn{}, false
	}
	// The school's words are the school's to read.
	if strings.HasPrefix(action, "school.") {
		return voiceOwn{}, false
	}
	c, ok := s.voiceChatOf(ctx, j, ch, addr, j.words)
	if !ok {
		return voiceOwn{}, false
	}
	if strings.HasPrefix(action, "school.") {
		return voiceOwn{}, false // the school's words, read as its own already
	}
	if s.schoolSumOf(ctx, c, j.words) {
		return voiceOwn{}, false // a parent's promise is no expense of the school's
	}
	w := s.everydayWorldOf(ctx, c)
	rest, phrase, day := voiceDay(j.words, j.saidAt)
	// take is a sentence read, as the words now say it. A record of
	// another day is read without its day, and kept under it.
	take := func(read func(string, everydayWorld) (everydayRead, bool)) (voiceOwn, bool) {
		own := voiceOwn{}
		r, ok := read(j.words, w)
		if phrase != "" && (!ok || r.record()) {
			if r, ok = read(rest, w); ok && !r.record() {
				return own, false // asked of that day, and read without it
			}
			own.dayPhrase, own.on = phrase, day
		}
		if !ok {
			return own, false
		}
		oj := j
		oj.words = r.Say
		own.words, own.tap = r.Say, r.Tap
		own.kind, own.action, own.amount, own.rd = s.voiceKind(ctx, oj, ch, addr)
		if own.kind == "" && r.Kind == "" && own.rd.ok {
			own.action = r.Action // half said: what it lacks is asked
		} else if own.kind == "" || own.action != r.Action && r.Action != "" {
			own.kind, own.action, own.rd = r.Kind, r.Action, voiceReading{}
		}
		// What has not happened is no record, however it was read (VT1).
		if r.record() && voiceAtOnce[own.action] && voiceNotDone(voiceToRead(heard), own.action) {
			return voiceOwn{}, false
		}
		return own, true
	}
	if own, ok := take(everyday); ok {
		return own, true
	}
	did := action
	if did == "" && rd.ok {
		did = rd.a.ID
	}
	own, ok := take(everydayLoose)
	if !ok {
		return voiceOwn{}, false
	}
	same := own.action == did
	switch {
	case kind == "":
		// Nothing else reads it, or only half.
		return own, true
	case voiceRecords(kind, action, rd):
		// Read as a record: its parts may say it is another ("give me two
		// thousand from the money wey she dey owe" is paid, not owed), what
		// was sold is owed for, or what came in is known by its name.
		credit := strings.Contains(own.words, " on credit") && !strings.Contains(strings.ToLower(j.words), "credit")
		odd := false
		// What was sold, its day and what is told before it aside.
		dj := j
		if phrase != "" {
			dj.words = rest
		}
		if did == "sales.sell" {
			dj.words = voiceSale(dj.words)
		}
		if dj.words != j.words {
			_, _, _, rd = s.voiceKind(ctx, dj, ch, addr)
		}
		if (did == "stock.add" || did == "sales.sell") && rd.ok && w.items != nil {
			what := rd.er.Values["what"]
			if what == "" {
				what = rd.er.Values["item"]
			}
			odd = what != "" && evLeftover(voiceToRead(what), w.items()) || did == "stock.add" && strings.Contains(j.words, ", ")
		}
		return own, !same && (voiceAtOnce[own.action] || own.kind == "held") || same && (credit || odd)
	case kind == "read":
		// Taken for a question, and none.
		return own, own.kind != "read"
	case kind == "pay":
		// Paid already, not to be paid.
		return own, evWePaid(j.words) && voiceAtOnce[own.action]
	case kind == "held" && action == "money.invoice":
		return own, same || own.action == "owe.paid"
	case kind == "held" && action == "owe.send":
		// What they owe told, not asked to be sent.
		return own, voiceAtOnce[own.action] && !evTellThem.MatchString(everydayTidy(j.words))
	case kind == "waiting":
		return own, own.action == "owe.send"
	}
	return voiceOwn{}, false
}
