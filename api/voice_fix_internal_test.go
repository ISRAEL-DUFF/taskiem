package api

import (
	"slices"
	"strings"
	"testing"
)

func fixFacts(action, who string, kobo int64) voiceFacts {
	in := func(names ...string) func(string) bool {
		return func(n string) bool {
			return slices.ContainsFunc(names, func(x string) bool {
				return strings.EqualFold(x, n) || strings.EqualFold(x, strings.TrimSuffix(n, "s"))
			})
		}
	}
	return voiceFacts{action: action, who: who, kobo: kobo, thing: in("rice", "indomie", "beans", "bag of rice"), person: in("bisi", "bola", "ada")}
}

// What a correction makes of a record's words (VT4 vt-correct).
func TestVoiceFixWords(t *testing.T) {
	const sale = "sold 2 bags of rice for 90,000 cash"
	const two = "sold 2 bags of rice 90000, 3 cartons of indomie 27000 cash"
	for _, x := range []struct {
		action, who string
		kobo        int64
		as, said    string
		want        string // "" for not clear what it changes
		alt         int64
	}{
		{"sales.sell", "", 9000000, sale, "no, it was 3", "sold 3 bags of rice for 90,000 cash", 13500000},
		{"sales.sell", "", 9000000, sale, "sorry it was 3 bags", "sold 3 bags of rice for 90,000 cash", 13500000},
		{"sales.sell", "", 9000000, sale, "no it was three bags not two", "sold 3 bags of rice for 90,000 cash", 13500000},
		{"sales.sell", "", 9000000, sale, "it was 3 bags, not 2", "sold 3 bags of rice for 90,000 cash", 13500000},
		{"sales.sell", "", 9000000, sale, "not 2, 3", "", 0},
		{"sales.sell", "", 9000000, sale, "no, not 2 but 3", "sold 3 bags of rice for 90,000 cash", 13500000},
		{"sales.sell", "", 9000000, sale, "change it from 2 to 3", "sold 3 bags of rice for 90,000 cash", 13500000},
		{"sales.sell", "", 9000000, sale, "no, 3 bags for 135k", "sold 3 bags of rice for 135000 cash", 0},
		{"sales.sell", "", 9000000, sale, "abeg no, na 3 bags", "sold 3 bags of rice for 90,000 cash", 13500000},
		{"sales.sell", "", 9000000, sale, "na 85k", "sold 2 bags of rice for 85000 cash", 0},
		{"sales.sell", "", 9000000, sale, "change that to 80,000", "sold 2 bags of rice for 80000 cash", 0},
		{"sales.sell", "", 9000000, sale, "sorry, it was eighty five thousand", "sold 2 bags of rice for 85000 cash", 0},
		{"sales.sell", "", 9000000, sale, "no it was 44k each", "sold 2 bags of rice at 44000 each cash", 0},
		{"sales.sell", "", 9000000, "sold 2 bags of rice at 45000 each cash", "sorry 3 bags", "sold 3 bags of rice at 45000 each cash", 0},
		{"sales.sell", "", 9000000, "sold 2 bags of rice at 45000 each cash", "no, 44k", "sold 2 bags of rice at 44000 each cash", 0},
		{"sales.sell", "", 9000000, "sold 2 bags of rice at 45000 each cash", "no, 88k", "sold 2 bags of rice for 88000 cash", 0},
		{"sales.sell", "", 9000000, sale, "it was transfer, not cash", "sold 2 bags of rice for 90,000 transfer", 0},
		{"sales.sell", "", 9000000, sale, "no, she paid by transfer", "sold 2 bags of rice for 90,000 transfer", 0},
		{"sales.sell", "", 9000000, sale, "sorry, it was on credit to Bisi", "sold 2 bags of rice for 90,000 on credit to Bisi", 0},
		{"sales.sell", "Bisi", 9000000, "sold 2 bags of rice for 90,000 on credit to Bisi", "it was Bola, not Bisi", "sold 2 bags of rice for 90,000 on credit to Bola", 0},
		{"sales.sell", "Bisi", 9000000, "sold 2 bags of rice for 90,000 on credit to Bisi, paid 20000", "no, it was cash", "sold 2 bags of rice for 90,000 cash", 0},
		{"sales.sell", "Bisi", 9000000, "sold 2 bags of rice for 90,000 on credit to Bisi, paid 20000", "it was 30,000 not 20,000", "sold 2 bags of rice for 90,000 on credit to Bisi, paid 30000", 0},
		{"sales.sell", "", 9000000, sale, "it was beans, not rice", "sold 2 bags of beans for 90,000 cash", 0},
		{"sales.sell", "", 9000000, sale, "no, it was beans", "sold 2 bags of beans for 90,000 cash", 0},
		{"sales.sell", "", 9000000, sale, "no, 3 bags of beans", "sold 3 bags of beans for 90,000 cash", 0},
		{"sales.sell", "", 9000000, sale, "it was yesterday", "sold 2 bags of rice for 90,000 cash yesterday", 0},
		{"sales.sell", "", 9000000, sale, "make it 3 bags", "sold 3 bags of rice for 90,000 cash", 13500000},
		{"sales.sell", "", 9000000, sale, "no, it was half a bag", "sold half a bag of rice for 90,000 cash", 0},
		{"sales.sell", "", 4500000, "sold a bag of rice for 45,000 cash", "sorry two bags", "sold 2 bags of rice for 45,000 cash", 9000000},
		{"sales.sell", "", 0, two, "no, 4 cartons", "sold 2 bags of rice 90000, 4 cartons of indomie 27000 cash", 0},
		{"sales.sell", "", 0, two, "no it was 5", "", 0},
		{"money.spent", "", 500000, "spent 5000 on fuel", "change that to 6,000", "spent 6000 on fuel", 0},
		{"money.spent", "", 500000, "spent 5000 on fuel", "change that to 6", "spent 6000 on fuel", 0},
		{"money.spent", "", 500000, "spent 5000 on fuel", "sorry six thousand five hundred", "spent 6500 on fuel", 0},
		{"money.spent", "", 500000, "spent 5000 on fuel", "it was diesel not fuel", "spent 5000 on diesel", 0},
		{"money.spent", "", 500000, "spent 5000 on fuel", "it was transfer, not cash", "", 0},
		{"owe.add", "Bisi", 500000, "Bisi owes 5000", "no, it was Bola", "Bola owes 5000", 0},
		{"owe.add", "Bisi", 500000, "Bisi owes 5000", "no, 7k", "Bisi owes 7000", 0},
		{"owe.paid", "Ada", 200000, "Ada paid 2,000 cash", "it was transfer not cash", "Ada paid 2,000 transfer", 0},
		{"stock.add", "", 0, "add 20 cartons of indomie", "no, 30 cartons", "add 30 cartons of indomie", 0},
		{"stock.add", "", 0, "add 20 cartons of indomie", "it was thirty", "add 30 cartons of indomie", 0},
		{"stock.adjust", "", 0, "adjust rice -2 spoilt", "no it was 3", "adjust rice -3 spoilt", 0},
	} {
		f, ok := readVoiceFix(x.said)
		if !ok {
			if x.want != "" {
				t.Errorf("%q: not read as a correction", x.said)
			}
			continue
		}
		got, ok := voiceApplyFix(x.as, fixFacts(x.action, x.who, x.kobo), f)
		if !ok {
			got = voiceFixed{}
		}
		if got.words != x.want || got.alt != x.alt {
			t.Errorf("%q, %q: %q alt %d, want %q alt %d (%+v)", x.as, x.said, got.words, got.alt, x.want, x.alt, f)
		}
	}
}

// Words only shaped like a correction are none: read as they always are.
func TestVoiceFixNot(t *testing.T) {
	x := fixFacts("sales.sell", "", 9000000)
	for _, said := range []string{
		"it was a good day", "no sale today", "no rice", "no cash", "no", "sorry", "sorry I am late", "no, Bisi paid 5,000",
		"sold 3 bags of rice for 135k", "I sold 3 bags", "it's 5k", "na so", "na him", "make it nice", "change the price of rice to 50,000",
		"Bisi paid cash", "she paid 5,000 cash", "it was raining", "how much was it?", "no it was the driver", "na Bisi carry am", "actually I spent 5k on fuel",
		"no transfer yet", "make it a rule", "the price is 5,000", "no light since morning", "sorry, call Bisi", "it was nice to see 3 people",
		"note it was 3 bags", "not yet", "na 5,000 Bisi pay",
	} {
		if f, ok := readVoiceFix(said); ok {
			if got, ok := voiceApplyFix("sold 2 bags of rice for 90,000 cash", x, f); ok {
				t.Errorf("%q: %q (%+v)", said, got.words, f)
			}
		}
	}
}

// What undoes, and what only sounds like it.
func TestVoiceUndoWords(t *testing.T) {
	for said, want := range map[string]voiceUndoWords{
		"undo that": {}, "undo": {}, "Undo it please.": {}, "cancel that sale": {kind: "sale"}, "delete the last one": {last: true},
		"abeg remove am": {}, "no, cancel that": {}, "delete the last sale": {kind: "sale", last: true}, "please delete that expense": {kind: "money"},
		"cancel that payment": {kind: "payment"}, "sorry, delete that one I just recorded": {}, "undo both": {all: true}, "undo all of them": {all: true},
		"can you undo that": {}, "I want to cancel that debt": {kind: "debt"}, "remove that sale of rice": {kind: "sale", of: "rice"}, "comot am": {},
		"don't record that": {}, "that was a mistake, delete it": {}, "delete everything I just said": {all: true},
	} {
		if got, ok := readVoiceUndo(said); !ok || got != want {
			t.Errorf("%q: %+v %v, want %+v", said, got, ok, want)
		}
	}
	for _, said := range []string{"cancel", "delete", "cancel Bisi's booking", "cancel order 25", "remove rice from my page", "delete everything", "cancel the meeting",
		"undo the seat belt", "remove the stock room key", "cancel all orders", "delete all my sales", "cancel that and call Bisi", "forget", "ignore Bisi", "don't record", "cancel the invoice for Ada tomorrow morning when she comes"} {
		if got, ok := readVoiceUndo(said); ok && got.of == "" {
			t.Errorf("%q: %+v", said, got)
		}
	}
}

func TestVoiceAgainWords(t *testing.T) {
	for _, x := range []struct {
		action, who string
		kobo        int64
		as, said    string
		want        string
	}{
		{"sales.sell", "", 9000000, "sold 2 bags of rice for 90,000 cash", "same thing for Indomie, 2 cartons", "sold 2 cartons of Indomie cash"},
		{"sales.sell", "", 9000000, "sold 2 bags of rice for 90,000 cash", "same for Indomie", "sold 2 Indomie cash"},
		{"sales.sell", "", 9000000, "sold 2 bags of rice for 90,000 cash", "same again with 3 cartons of indomie for 27k", "sold 3 cartons of indomie for 27000 cash"},
		{"sales.sell", "", 9000000, "sold 2 bags of rice for 90,000 cash", "do the same for beans but transfer", "sold 2 beans transfer"},
		{"sales.sell", "Bisi", 9000000, "sold 2 bags of rice for 90,000 on credit to Bisi", "same for Bola", "sold 2 bags of rice for 90,000 on credit to Bola"},
		{"sales.sell", "Bisi", 9000000, "sold 2 bags of rice for 90,000 on credit to Bisi", "same for indomie, 3 cartons", "sold 3 cartons of indomie on credit to Bisi"},
		{"money.spent", "", 500000, "spent 5000 on fuel", "same for diesel", "spent 5000 on diesel"},
		{"money.spent", "", 500000, "spent 5000 on fuel", "same for diesel, 7k", "spent 7000 on diesel"},
		{"owe.add", "Bisi", 500000, "Bisi owes 5000", "same for Bola", "Bola owes 5000"},
		{"stock.add", "", 0, "add 20 cartons of indomie", "same for rice, 5 bags", "add 5 bags of rice"},
	} {
		f, ok := readVoiceAgain(x.said)
		if !ok {
			t.Errorf("%q: not read", x.said)
			continue
		}
		if got, ok := voiceApplyAgain(x.as, fixFacts(x.action, x.who, x.kobo), f); !ok || got != x.want {
			t.Errorf("%q, %q: %q %v, want %q (%+v)", x.as, x.said, got, ok, x.want, f)
		}
	}
}

func TestVoiceRecallWords(t *testing.T) {
	for _, said := range []string{"what did I just record", "what did I just say", "wetin I just record", "repeat that", "what was my last record", "read it back", "what did you record", "say that again"} {
		if !voiceRecalls(said) {
			t.Errorf("%q: not read", said)
		}
	}
	for _, said := range []string{"what did I sell today", "what did I sell", "what did Bisi say", "read my messages", "what did I spend this week"} {
		if voiceRecalls(said) {
			t.Errorf("%q: read", said)
		}
	}
}

// A record undone whose new one was not made is said so, never left
// unsaid.
func TestVoiceShowChangeUndone(t *testing.T) {
	j := voiceJob{follow: &voiceFollow{Op: followRedo, Before: "2 bags Rice, ₦90,000 in cash", As: "sold 3 bags of rice for 90000 cash"}}
	end := voiceEnd{state: "unsorted", q: voiceQuestion{ask: "words", text: "Which rice?"}}
	voiceShowChange(j, &end)
	if !strings.Contains(end.q.text, "was undone, but the new one is not recorded yet") || !strings.Contains(end.q.text, "Which rice?") {
		t.Errorf("%q", end.q.text)
	}
	end = voiceEnd{state: "recorded", line: "Recorded S-1: 3 bags Rice, ₦90,000 in cash.\nmore"}
	voiceShowChange(j, &end)
	if got := voiceLine(end.line); got != "Recorded S-1: 3 bags Rice, ₦90,000 in cash. · Before: 2 bags Rice, ₦90,000 in cash." {
		t.Errorf("%q", got)
	}
}
