package api

import "testing"

// Payment words read as the Pay topic's commands make them and as people
// write them; what is not a payment is left alone.
func TestReadPayWords(t *testing.T) {
	for _, c := range []struct {
		in   string
		want payCommand
	}{
		{"send 45k to @chidi for a delivery", payCommand{AmountKobo: 4500000, Payee: "chidi", Purpose: "delivery", For: "a delivery"}},
		{"pay @chidi 45,000 for wages", payCommand{AmountKobo: 4500000, Payee: "chidi", Purpose: "wages", For: "wages"}},
		{"send 45k to @chidi for a delivery: rice to Ikeja", payCommand{AmountKobo: 4500000, Payee: "chidi", Purpose: "delivery", Note: "rice to Ikeja", For: "a delivery: rice to Ikeja"}},
		{"send @chidi 5k", payCommand{AmountKobo: 500000, Payee: "chidi", Purpose: "other"}},
		{"send 2000 to chidi", payCommand{AmountKobo: 200000, Payee: "chidi", Purpose: "other", Said: "chidi"}},
		{"transfer 45k to 0123456789 gtbank for stock bought", payCommand{AmountKobo: 4500000, AccountNumber: "0123456789", BankName: "Guaranty Trust Bank", BankWords: "gtbank", Purpose: "stock", For: "stock bought"}},
		{"send 5k to 0123 456 789 first bank for the generator", payCommand{AmountKobo: 500000, AccountNumber: "0123456789", BankName: "First Bank of Nigeria", BankWords: "first bank", Purpose: "other", PurposeNote: "the generator", For: "the generator"}},
		{"send 5k to 0123456789", payCommand{AmountKobo: 500000, AccountNumber: "0123456789", Purpose: "other"}},
		// A digit lost or too many, a bank Taskiem does not know, and one
		// with "for" in its name (voice.md §39).
		{"send 3k to 012345678 access bank", payCommand{AmountKobo: 300000, Digits: "012345678", BankName: "Access Bank", BankWords: "access bank", Purpose: "other"}},
		{"send 3k to 01234567890 access bank", payCommand{AmountKobo: 300000, Digits: "01234567890", BankName: "Access Bank", BankWords: "access bank", Purpose: "other"}},
		{"send 3k to 0123456784 bayo microfinance", payCommand{AmountKobo: 300000, AccountNumber: "0123456784", BankWords: "bayo microfinance", Purpose: "other"}},
		{"send 3k to 0123456784 united bank for africa", payCommand{AmountKobo: 300000, AccountNumber: "0123456784", BankName: "United Bank for Africa", BankWords: "UBA", Purpose: "other"}},
		// A name as said, found among the saved accounts or asked about (VC2).
		{"send 5k to Ada Obi", payCommand{AmountKobo: 500000, Purpose: "other", Said: "Ada Obi"}},
		{"pay Chidi 5k for transport", payCommand{AmountKobo: 500000, Purpose: "delivery", Said: "Chidi", For: "transport"}},
	} {
		got, ok := readPayWords(c.in)
		if !ok || got != c.want {
			t.Errorf("%q: %+v %v, want %+v", c.in, got, ok, c.want)
		}
	}
	for _, in := range []string{
		"send invoice to Ada 5000", "send @chidi the invoice", "send @chidi 500 airtime", "send 2 bags to Ada Obi", "pay TK-A1B2C3", "transfer stock to the shop",
		"send 5k to 01234 for rice", "pay @chidi", "pay salaries", "pay light bill", "pay electricity 5k for meter 45012345678", "pay rent 50k", "pay dstv 8k", "pay the staff 30k",
	} {
		if got, ok := readPayWords(in); ok {
			t.Errorf("%q read as a payment: %+v", in, got)
		}
	}
}
