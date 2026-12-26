package api

import (
	"bytes"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/matching"
)

// Cash in with what it was (docs/spec/money-in-not-for-an-invoice.md
// §3.5): a reason when its words name one, Other in the words after
// "for", and as always without such words.
func TestCashInReason(t *testing.T) {
	for _, tc := range []struct {
		text                string
		kobo                int64
		reason, words, note string
		description         string
	}{
		{"cash in 50,000 loan from Ade", 5000000, matching.ReasonLoan, "", "from Ade", "loan from Ade"},
		{"cash in 200k my money", 20000000, matching.ReasonOwnerMoney, "", "", "my money"},
		{"cash in 200k owner's money", 20000000, matching.ReasonOwnerMoney, "", "", "owner's money"},
		{"cash in 10k I put in", 1000000, matching.ReasonOwnerMoney, "", "", "I put in"},
		{"cash in 30k sale", 3000000, matching.ReasonSale, "", "", "sale"},
		{"cash in 40k from our account", 4000000, matching.ReasonOwnTransfer, "", "", "from our account"},
		{"cash in 40k transfer from my account", 4000000, matching.ReasonOwnTransfer, "", "", "transfer from my account"},
		{"cash in 5k sent by mistake", 500000, matching.ReasonNotOurs, "", "", "sent by mistake"},
		{"cash in 5k not ours", 500000, matching.ReasonNotOurs, "", "", "not ours"},
		{"cash in 50k for POS settlement", 5000000, matching.ReasonOther, "POS settlement", "", "POS settlement"},
		{"cash in 50k for a loan", 5000000, matching.ReasonLoan, "", "", "a loan"},
		{"cash in 20,000 till", 2000000, "", "", "", "till"},
		{"cash in 20,000", 2000000, "", "", "", "Cash in"},
	} {
		m, command, ok := parseMoneyCommand(tc.text)
		if !command || !ok || m.AmountKobo != tc.kobo || m.Reason != tc.reason || m.Words != tc.words || m.Note != tc.note || m.Description != tc.description {
			t.Errorf("%q: %+v command %v ok %v", tc.text, m, command, ok)
		}
	}
	// Cash out never has one.
	if m, _, _ := parseMoneyCommand("cash out 5k loan"); m.Reason != "" {
		t.Errorf("cash out: %+v", m)
	}
	// Other's words are at most 60 characters.
	m, _, ok := parseMoneyCommand("cash in 5k for " + strings.Repeat("grant ", 20))
	if !ok || m.Reason != matching.ReasonOther || len([]rune(m.Words)) > matching.MaxWords {
		t.Errorf("long words: %+v", m)
	}
}

// The words in the other languages (drafts).
func TestCashInReasonInOtherLanguages(t *testing.T) {
	for _, tc := range []struct {
		tag    lang.Tag
		text   string
		reason string
	}{
		{lang.PCM, "cash in 50k na loan", matching.ReasonLoan},
		{lang.YO, "owó wọlé 50,000 owó mi", matching.ReasonOwnerMoney},
		{lang.HA, "kuɗi ya shigo 50,000 bashi", matching.ReasonLoan},
		{lang.IG, "ego batara 50,000 ego mbinye", matching.ReasonLoan},
	} {
		mm, matched := lang.MatchIntent(tc.text, []lang.Tag{tc.tag, lang.EN})
		var m chatMoney
		var ok bool
		if matched && mm.Intent == lang.IntentCashIn {
			m, _, ok = parseMoneyWords(mm)
		} else {
			m, _, ok = parseMoneyCommand(tc.text, tc.tag)
		}
		if !ok || m.Reason != tc.reason {
			t.Errorf("%s %q: %+v (matched %v %+v)", tc.tag, tc.text, m, matched, mm)
		}
	}
	for _, tc := range []struct {
		tag    lang.Tag
		text   string
		reason string
	}{
		{lang.PCM, "na my money", matching.ReasonOwnerMoney},
		{lang.YO, "ó jẹ́ owó mi", matching.ReasonOwnerMoney},
		{lang.HA, "kuskure", matching.ReasonNotOurs},
		{lang.IG, "ọ bụ ego mbinye", matching.ReasonLoan},
	} {
		x, ask, ok := moneyInAnswer(tc.text, []lang.Tag{tc.tag, lang.EN})
		if !ok || ask || x.Reason != tc.reason {
			t.Errorf("%s %q: %+v %v %v", tc.tag, tc.text, x, ask, ok)
		}
	}
}

// A reply to a money-in message: a reason with its note, Other after
// "for", Not for an invoice asking, and words that say none.
func TestMoneyInAnswer(t *testing.T) {
	en := []lang.Tag{lang.EN}
	for _, tc := range []struct {
		text         string
		reason, note string
		words        string
		ask, ok      bool
	}{
		{"that was my money", matching.ReasonOwnerMoney, "", "", false, true},
		{"It was a loan from Mama Bisi", matching.ReasonLoan, "from Mama Bisi", "", false, true},
		{"loan", matching.ReasonLoan, "", "", false, true},
		{"sale", matching.ReasonSale, "", "", false, true},
		{"for POS settlement", matching.ReasonOther, "", "POS settlement", false, true},
		{"not for an invoice", "", "", "", true, true},
		{"thanks", "", "", "", false, false},
	} {
		x, ask, ok := moneyInAnswer(tc.text, en)
		if ok != tc.ok || ask != tc.ask || x.Reason != tc.reason || x.Note != tc.note || x.Words != tc.words {
			t.Errorf("%q: %+v ask %v ok %v", tc.text, x, ask, ok)
		}
	}
}

// The buttons are signed: each reason, the business's words, and a
// forged one refused; every payload fits WhatsApp's 200 characters.
func TestExplainButtons(t *testing.T) {
	key := bytes.Repeat([]byte{7}, 32)
	b := explainButton{Action: explainReason, Tenant: uuid.New(), Entry: uuid.New(), User: uuid.New(), Reason: matching.ReasonOther,
		Words: strings.Repeat("é", maxButtonWords/2)}
	p := signExplainButton(key, b)
	if len(p) > 200 {
		t.Errorf("%d characters", len(p))
	}
	got, err := parseExplainButton(key, p)
	if err != nil || got != b {
		t.Fatalf("read back: %+v %v", got, err)
	}
	for _, r := range matching.Reasons {
		b := explainButton{Action: explainReason, Tenant: uuid.New(), Entry: uuid.New(), User: uuid.New(), Reason: r.Reason}
		if got, err := parseExplainButton(key, signExplainButton(key, b)); err != nil || got.Reason != r.Reason {
			t.Errorf("%s: %+v %v", r.Reason, got, err)
		}
	}
	if _, err := parseExplainButton(bytes.Repeat([]byte{8}, 32), p); err == nil {
		t.Error("another key's button was read")
	}
	if _, err := parseExplainButton(key, p[:len(p)-2]+"AA"); err == nil && !strings.HasSuffix(p, "AA") {
		t.Error("a forged button was read")
	}
	// A reason button with no reason is not one.
	if _, err := parseExplainButton(key, signExplainButton(key, explainButton{Action: explainReason, Reason: "nope"})); err == nil {
		t.Error("a reason with no reason was read")
	}
}
