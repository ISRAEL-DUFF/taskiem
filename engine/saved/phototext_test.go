package saved

import "testing"

func TestPhotoText(t *testing.T) {
	for in, want := range map[string]string{
		"GTBank O123456789":              "GTBank 0123456789",
		"2O3456789l UBA":                 "2034567891 UBA",
		"Acct: 0l23 456 789":             "Acct: 0123 456 789",
		"Chidi Okeke 0123456789 GTB 45k": "Chidi Okeke 0123456789 GTB 45k",
		"Bola Ade\nOpay 8O31234567 5k":   "Bola Ade\nOpay 8031234567 5k",
		// Words stay words; a name with a letter like a digit is not touched.
		"BOSS Lagos":     "BOSS Lagos",
		"Total: N45,000": "Total: N45,000",
		// Mostly letters: left alone.
		"SOIL 12": "SOIL 12",
		// A word joined with '-' is judged a part at a time: a part of
		// letters alone is left as it is.
		"Chidi GTB-2034567891 45k": "Chidi GTB-2034567891 45k",
		"ID-12345":                 "ID-12345",
		"GTB-2O34567891":           "GTB-2034567891",
		"08O3-1234-567":            "0803-1234-567",
		// One look-alike letter at the end, after digits, is a unit or a
		// plural.
		"500g":       "500g",
		"5000s":      "5000s",
		"Rice 500g":  "Rice 500g",
		"12345l":     "12345l",
		"5O00s":      "5000s",
		"012345678l": "0123456781", // as long as an account number: a digit
		// An account number written by hand, its digits apart.
		"0 7 3 9 2 4 5 1 8 6\nAccess Bank":                       "0739245186\nAccess Bank",
		"Account Number\n1 3 5 8 7 6 2 9 04\nBank Name: GT Bank": "Account Number\n1358762904\nBank Name: GT Bank",
		"Account Number\nI 3 S 8 7 b 2 9 0 4":                    "Account Number\n1358762904",
		"D 7 39 2 4 5l 8 6":                                      "0739245186",
		"/ 3 5 8 7 6 2 9 0 4":                                    "1358762904",
		"Acct no: 0 7 3 9 2 4 5 1 8 6 Access":                    "Acct no: 0739245186 Access",
		"135 8762 9 04\nGTBank":                                  "1358762904\nGTBank",
		"1. 0 7 3 9 2 4 5 1 8 6 Access 45k":                      "1. 0739245186 Access 45k",
		"Chidi 0 7 3 9 2 4 5 1 8 6 5000":                         "Chidi 0739245186 5000",
		"0 8 0 3 1 2 3 4 5 6 7":                                  "08031234567",
		// Not a number written apart: amounts, a row of marks, too many
		// letters, nine digits.
		"12 500 25 000":                  "12 500 25 000",
		"1 1 1 1 1 1 1 1 1 1":            "1 1 1 1 1 1 1 1 1 1",
		"l l l i i S O b 2 3":            "l l l i i S O b 2 3",
		"0 7 3 9 2 4 5 1 8\nAccess Bank": "0 7 3 9 2 4 5 1 8\nAccess Bank",
		"Rice 2 4500 9000":               "Rice 2 4500 9000",
	} {
		if got := PhotoText(in); got != want {
			t.Errorf("PhotoText(%q) = %q, want %q", in, got, want)
		}
	}
	// Read after: the account and its bank, the bank joined to the number.
	if r := Read(PhotoText("Chidi GTB-2034567891 45k")); r.Details["account_number"] != "2034567891" || r.Details["bank_name"] == "" {
		t.Errorf("read with the bank joined: %+v", r)
	}
	// Read after: the account and its bank.
	if r := Read(PhotoText("Access Bank\nO69O123456\nADA OBI")); r.Details["account_number"] != "0690123456" || r.Details["bank_name"] != "Access Bank" {
		t.Errorf("read: %+v", r)
	}
}

// A number put together is likely, not sure; one read whole is sure.
func TestPhotoGuessed(t *testing.T) {
	for text, want := range map[string]bool{
		"0 7 3 9 2 4 5 1 8 6\nAccess Bank": true,
		"O739245186 Access Bank":           true,
		"0739245186\nAccess Bank":          false,
		"073 924 5186\nAccess Bank":        false,
	} {
		if n := Read(PhotoText(text)).Details["account_number"]; n != "0739245186" {
			t.Errorf("%q: read %q", text, n)
		}
		if got := PhotoGuessed(text, "0739245186"); got != want {
			t.Errorf("PhotoGuessed(%q) = %v", text, got)
		}
	}
}
