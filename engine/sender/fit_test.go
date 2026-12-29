package sender

import (
	"strings"
	"testing"
)

func TestFitSMS(t *testing.T) {
	link := "https://pages.taskiem.example/r/" + strings.Repeat("x", 32)
	words := "✓ Paid. We received ₦15,000 for invoice INV-0008 at 14:05. Thank you!\nReceipt RCT-2026-0042"
	full := words + "\nView receipt: " + link + "\nYour orders with Ada Stores and Kitchen: " + link
	if Segments("Ada Stores and Kitchen: "+full) <= MaxSegments {
		t.Fatal("the message is meant to be too long as written")
	}
	got := FitSMS("Ada Stores and Kitchen", full, words)
	if Segments("Ada Stores and Kitchen: "+got) > MaxSegments || !strings.Contains(got, "We received N15,000 for") || strings.Count(got, link) != 2 {
		t.Fatalf("in plain letters, both links kept: %q", got)
	}
	// What fits as written goes as written.
	if got := FitSMS("Ada", words); got != words {
		t.Fatalf("changed: %q", got)
	}
	// Yoruba and Hausa stay readable without their marks.
	if got := PlainSMS("A gba ₦5,000 lọ́wọ́ yín. Ẹ ṣé o! Mun karɓi kuɗin"); got != "A gba N5,000 lowo yin. E sé o! Mun karbi kudin" {
		t.Fatalf("plain: %q", got)
	}
	// Nothing fits: the last, cut.
	long := strings.Repeat("Too long to send. ", 60)
	if got := FitSMS("Ada", long, long); Segments("Ada: "+got) != MaxSegments || !strings.HasSuffix(got, "...") {
		t.Fatalf("cut: %d parts", Segments("Ada: "+got))
	}
	// A name with a letter GSM-7 lacks does not make plain words longer.
	if got := signedSMS("Adébáyò Foods", "Paid. Thank you"); got != "Adébayò Foods: Paid. Thank you" {
		t.Fatalf("the name: %q", got)
	}
	if got := signedSMS("Adébáyò Foods", "Paid ₦500"); got != "Adébáyò Foods: Paid ₦500" {
		t.Fatalf("the name with words not plain: %q", got)
	}
}
