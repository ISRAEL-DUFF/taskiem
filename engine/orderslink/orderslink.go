// Package orderslink is what the api role and the public host share about
// a customer's "Your orders" link (docs/spec/invoices-and-money-log.md
// §6.9, migration 01502): a page of the form host, /s/<token>, where a
// customer who only uses WhatsApp, Telegram or SMS sees their own sales
// with one business, once a code sent to their own chat says it is them.
//
// The api role makes the link (one per customer per business), sends its
// codes, works out what the page shows (View, from engine/sales) and draws
// its PDFs; the public host reads them sealed under its key through narrow
// functions, checks codes and remembers a browser that passed one.
package orderslink

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
)

// The link's limits (01502 keeps those the database counts).
const (
	// CodeTTL is how long a code works.
	CodeTTL = 10 * time.Minute
	// ResendAfter is how soon another code may be asked for.
	ResendAfter = time.Minute
	// MaxTries wrong codes lock the link for LockFor.
	MaxTries = 5
	LockFor  = time.Hour
	// BrowserFor is how long a browser that passed a code is remembered.
	BrowserFor = 30 * 24 * time.Hour
	// MostSales is how many of the newest sales the page holds.
	MostSales = 200
)

// Channels a link's codes go to.
const (
	WhatsApp = "whatsapp"
	Telegram = "telegram"
	SMS      = "sms"
)

// TokenRe is a link's token: 27 base64url characters (160 random bits),
// unlike a family page's 32 or a form status reference, which share /s/.
var TokenRe = regexp.MustCompile(`^[A-Za-z0-9_-]{27}$`)

// NewToken is a new link's token.
func NewToken() (string, error) {
	b := make([]byte, 20)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// TokenShape reports whether token has the shape NewToken gives: 27
// characters of unpadded base64url (20 random bytes).
func TokenShape(token string) bool {
	if len(token) != 27 {
		return false
	}
	for _, c := range token {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '-', c == '_':
		default:
			return false
		}
	}
	return true
}

// TokenHash is what finds a link from its token.
func TokenHash(token string) []byte {
	h := sha256.Sum256([]byte("taskiem orders link " + token))
	return h[:]
}

// What each sealed value is sealed as (forms.Keys Seal's what).
func CodeAAD(link uuid.UUID) string { return "orders link code " + link.String() }
func FaceAAD(link uuid.UUID) string { return "orders link face " + link.String() }
func ViewAAD(link uuid.UUID) string { return "orders link view " + link.String() }
func PDFAAD(link uuid.UUID, what string) string {
	return "orders link pdf " + link.String() + " " + what
}

// CodeScope is a code's hash scope (forms.Keys CodeHash).
func CodeScope(link uuid.UUID) string { return "orders link " + link.String() }

// Code is a code sealed for the api role to send.
type Code struct {
	Code string `json:"code"`
}

// Face is what the page shows before the code: the customer's first name
// and initial, where the code goes, and a phone's last four digits.
type Face struct {
	Customer string `json:"customer,omitempty"`
	Channel  string `json:"channel"`
	Hint     string `json:"hint,omitempty"`
}

// View is what the page shows once the code passed: the customer's sales
// with the business, newest first, at most MostSales of them, with the
// totals of them all.
type View struct {
	At       time.Time `json:"at"`
	Customer string    `json:"customer,omitempty"`
	// WhatsApp is the business's own number's wa.me link, "" when none.
	WhatsApp string `json:"whatsapp,omitempty"`
	Totals   Totals `json:"totals"`
	Sales    []Sale `json:"sales"`
	// More: more sales than MostSales (the oldest are left out).
	More bool `json:"more,omitempty"`
}

// Totals are the list's four tiles.
type Totals struct {
	Sales       int   `json:"sales"`
	SoldKobo    int64 `json:"sold_kobo"`
	PaidKobo    int64 `json:"paid_kobo"`
	Receipts    int   `json:"receipts"`
	OwedKobo    int64 `json:"owed_kobo"`
	OwedSales   int   `json:"owed_sales"`
	CreditKobo  int64 `json:"credit_kobo"`
	CreditNotes int   `json:"credit_notes"`
}

// Sale is one sale: its row in the list and its page.
type Sale struct {
	ID         string    `json:"id"`
	Kind       string    `json:"kind"` // order or invoice
	Title      string    `json:"title"`
	Reference  string    `json:"reference"`
	What       string    `json:"what"`
	At         time.Time `json:"at"`
	AmountKobo int64     `json:"amount_kobo"`
	PaidKobo   int64     `json:"paid_kobo"`
	LeftKobo   int64     `json:"left_kobo"`
	State      string    `json:"state"` // to_pay, part_paid, paid, cancelled
	Search     string    `json:"search"`
	// The bar: Ordered, Invoiced, Paid (none, part, full).
	Ordered  bool   `json:"ordered"`
	Invoiced bool   `json:"invoiced"`
	PaidBar  string `json:"paid_bar"`
	DueOn    string `json:"due_on,omitempty"`
	Steps    []Step `json:"steps"`
	// Pay is where what is left is paid: the invoice's own page (/i/…),
	// or the order's status page; "" when there is none.
	Pay string `json:"pay,omitempty"`
}

// Step is one step of what happened.
type Step struct {
	Kind  string    `json:"kind"` // order, invoice, payment, credit, cancel
	At    time.Time `json:"at"`
	Title string    `json:"title"`
	Words string    `json:"words,omitempty"`
	Rows  []Row     `json:"rows,omitempty"`
	Doc   *Doc      `json:"doc,omitempty"`
}

// Row is a figure on a step's document box.
type Row struct {
	Label      string `json:"label"`
	AmountKobo int64  `json:"amount_kobo"`
}

// Doc is a step's document: its PDF is What under the sale.
type Doc struct {
	Type   string `json:"type"` // order, invoice, receipt, credit
	Number string `json:"number"`
	What   string `json:"what"` // order, invoice/<id>, receipt/<id>, credit/<id>
	Voided bool   `json:"voided,omitempty"`
}

// WhatRe is what a PDF of a sale may be: all, its order, or one of its
// documents.
var WhatRe = regexp.MustCompile(`^(all|order|(invoice|receipt|credit)/[0-9a-f-]{36})$`)

// Has reports whether the sale shows the document what (all and order
// included when it has an order).
func (s Sale) Has(what string) bool {
	switch what {
	case "all":
		return true
	case "order":
		return s.Ordered
	}
	for _, st := range s.Steps {
		if st.Doc != nil && st.Doc.What == what {
			return true
		}
	}
	return false
}

// ShortName is a name as the page shows it: the first name and the last
// name's initial ("Chidi Okafor" → "Chidi O.").
func ShortName(name string) string {
	parts := strings.Fields(name)
	switch len(parts) {
	case 0:
		return ""
	case 1:
		return clip(parts[0], 30)
	}
	last := parts[len(parts)-1]
	for _, r := range last {
		if unicode.IsLetter(r) {
			return clip(parts[0], 30) + " " + string(unicode.ToUpper(r)) + "."
		}
	}
	return clip(parts[0], 30)
}

func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

// Hint is a phone's last four digits ("" for a Telegram chat).
func Hint(channel, addr string) string {
	if channel == Telegram {
		return ""
	}
	digits := make([]rune, 0, len(addr))
	for _, r := range addr {
		if r >= '0' && r <= '9' {
			digits = append(digits, r)
		}
	}
	if len(digits) < 4 {
		return ""
	}
	return string(digits[len(digits)-4:])
}
