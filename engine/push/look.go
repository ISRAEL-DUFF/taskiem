package push

import (
	"encoding/json"
	"time"
)

// Look is how a push is drawn on a phone (docs/spec/chat-push.md, "What a phone shows"): the
// words said there when they are not the bell's, whose face it shows, the
// line icon of money and security, and its buttons. It travels with the
// push from whoever made it (push_outbox.look, or notifications.look for
// the bell's), and never holds what is kept sealed: a chat's words are
// opened when the push is sent.
type Look struct {
	// Title and Body are said in place of the bell's; empty: the bell's.
	Title string `json:"title,omitempty"`
	Body  string `json:"body,omitempty"`
	// More is a line of its own under the body ("Balance ₦312,400").
	More string `json:"more,omitempty"`
	// Sign is the line icon shown when nobody's face is (Signs).
	Sign string `json:"sign,omitempty"`
	// Who is whose face it shows, by name (its letters stand in for a
	// picture); Face says whose picture: "business:<id>".
	Who  string `json:"who,omitempty"`
	Face string `json:"face,omitempty"`
	// Buttons open a page of the app. None pays, approves or accepts by
	// itself: a locked phone must never do that.
	Buttons []Button `json:"buttons,omitempty"`
	// Chat: it tells of a message, so what its chat has unread is read and
	// shown with it when it is sent.
	Chat bool `json:"chat,omitempty"`
	// Payer is the deposit it tells of, whose payer's name is kept sealed
	// and said with it ("From Chidi Okafor").
	Payer string `json:"payer,omitempty"`
	// Always: it goes to every device of theirs, whatever kinds each takes
	// (money that did not go, the account's own changes, their work).
	Always bool `json:"always,omitempty"`
	// Ended: a person's own push that goes to every phone and browser of
	// theirs: those only a business of theirs notifies, and a phone signed
	// out in the last few minutes (a password changed signs every phone
	// out, and those must hear of it).
	Ended bool `json:"ended,omitempty"`
	// Hidden is what is said on a device that hides the words, when what
	// the sign says (hiddenWords) is not it.
	Hidden string `json:"hidden,omitempty"`
}

// The line icons (drawn by the app: R.drawable.sign_...).
const (
	SignIn       = "in"       // money that came in
	SignOut      = "out"      // money that went out
	SignNotSent  = "not_sent" // money that did not go
	SignApprove  = "approve"  // something to approve
	SignLock     = "lock"     // a sign-in, or a change to the account
	SignOrder    = "order"
	SignBill     = "bill"
	SignCustomer = "customer"
	SignCalendar = "calendar" // a booking
	SignStar     = "star"     // a rating
	SignSlip     = "slip"     // a payslip
	SignPeople   = "people"   // someone's work in a business
	SignCard     = "card"     // the Taskiem plan
	SignBars     = "bars"     // the morning's money
	SignClock    = "clock"    // what was due and is late
)

// hiddenWords is what a device that hides the words says of a push with a
// sign: what it is about, with no name and no amount.
var hiddenWords = map[string]string{
	SignIn:       "News about money",
	SignOut:      "News about money",
	SignBars:     "News about money",
	SignClock:    "News about money",
	SignNotSent:  "A payment needs you",
	SignLock:     "Your account changed. Open to check.",
	SignBill:     "A bill needs you",
	SignCalendar: "A new booking",
	SignStar:     "A new rating",
	SignSlip:     "Something for you",
	SignPeople:   "Something for you",
}

// Button is one button of a notification: its words, and the page of the
// app it opens.
type Button struct {
	Label string `json:"label"`
	Link  string `json:"link"`
}

// Line is one message of a chat's notification.
type Line struct {
	// From is who wrote it; empty in a chat with one person, whose name is
	// the title.
	From string `json:"from,omitempty"`
	Text string `json:"text"`
	At   int64  `json:"at"` // in milliseconds
}

// NewLine is a message's line as a notification shows it.
func NewLine(from, text string, at time.Time) Line {
	return Line{From: cut(from, 60), Text: cut(text, 300), At: at.UnixMilli()}
}

// Raw is l as kept beside a push; nil for a push with no look of its own.
func (l *Look) Raw() []byte {
	if l == nil {
		return nil
	}
	b, _ := json.Marshal(l)
	return b
}

// lookOf reads a look kept beside a push; one that cannot be read is none.
func lookOf(raw []byte) Look {
	var l Look
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &l)
	}
	return l
}

// Draws is what an app says it can do with a push when it registers
// (Subscription.Draws): 1 and up, it draws notifications itself from the
// data (faces, a chat's lines, Reply); 0, the phone draws a plain title and
// body.
const Draws = 1

// drawsItself is whether t is sent data only, for the app to draw. An
// iPhone's app is not woken for data alone, so it is always sent words.
func (t Target) drawsItself() bool {
	return t.Kind == App && t.Platform == "android" && t.Draws >= Draws
}

// fcmDataMax is the most bytes of data FCM carries (4096, with room for
// what it adds itself).
const fcmDataMax = 3600

// drawn is the data of a push an app draws itself.
func (p Payload) drawn() map[string]string {
	m := map[string]string{}
	put := func(k, v string) {
		if v != "" {
			m[k] = v
		}
	}
	put("title", p.Title)
	put("body", p.Body)
	put("more", p.More)
	put("sign", p.Sign)
	put("who", p.Who)
	put("face", p.Face)
	put("in", p.In)
	put("act", p.Act)
	if p.Group {
		m["group"] = "1"
	}
	if len(p.Buttons) > 0 {
		b, _ := json.Marshal(p.Buttons)
		m["buttons"] = string(b)
	}
	if len(p.Lines) > 0 {
		lines := p.Lines
		size := 0
		for _, v := range m {
			size += len(v)
		}
		b, _ := json.Marshal(lines)
		// The oldest go first when they do not all fit.
		for len(lines) > 1 && size+len(b) > fcmDataMax-600 {
			lines = lines[1:]
			b, _ = json.Marshal(lines)
		}
		m["lines"] = string(b)
	}
	return m
}
