package understanding

import "testing"

// The address in a message: a cue followed by no address gives way to
// the street the message gives; a day, a time, how many of a thing and
// "please" after the place are not the address's; "Way" in capitals with
// a place after it is a street.
func TestAddressInFixes(t *testing.T) {
	for in, want := range map[string]string{
		"Please deliver to me. 5 Allen Avenue, Ikeja":                   "5 Allen Avenue, Ikeja",
		"I need 2 crates. Deliver to my shop. 15 Admiralty Way, Lekki":  "15 Admiralty Way, Lekki",
		"deliver to Lekki phase 1 tomorrow":                             "Lekki phase 1",
		"deliver to Wuse 2 Abuja by 6pm":                                "Wuse 2 Abuja",
		"I'm at Ikeja, need 2 bags":                                     "Ikeja",
		"deliver to 100 Main Street Lekki 3 packs please":               "100 Main Street Lekki",
		"Address - 12 Ogui Road, Enugu":                                 "12 Ogui Road, Enugu",
		"2 cartons for 15 Admiralty Way Lekki":                          "15 Admiralty Way Lekki",
		"my house is at 15 Admiralty Way, Lekki":                        "15 Admiralty Way, Lekki",
		"deliver to Lekki phase 1 on 12th December":                     "Lekki phase 1",
		"deliver to Ikeja on Friday":                                    "Ikeja",
		"deliver to 5 May Street, Ikeja":                                "5 May Street, Ikeja",
		"deliver to Ikeja next to the church":                           "Ikeja next to the church",
		"I need 2 crates of eggs by the way":                            "",
		"send me 2 cartons of indomie the usual way":                    "",
		"I need 2 cartons of indomie delivered to 7 Awolowo Road Ikoyi": "7 Awolowo Road Ikoyi",
	} {
		ad, ok := Read(in, Options{}).AddressIn()
		if ad.Text != want || ok != (want != "") {
			t.Errorf("%q: %q %v, want %q", in, ad.Text, ok, want)
		}
	}
}

// What an address's places say: a place in another state gives way to
// the bigger place said with it; a name in several states is read with
// no state; a street's parts kept together; the new places of the list.
func TestReadAddressFixes(t *testing.T) {
	for _, c := range []struct {
		in, street, area, state string
	}{
		{"Gate, Ojo", "", "Ojo", "Lagos"},
		{"1st Gate, Festac", "", "Festac", "Lagos"},
		{"Challenge, Ilorin", "", "Ilorin", "Kwara"},
		{"Gate, Ibadan", "", "Gate", "Oyo"},
		{"Tudun Wada", "", "Tudun Wada", ""},
		{"Tudun Wada, Kano", "", "Tudun Wada", "Kano"},
		{"Egbeda", "", "Egbeda", ""},
		{"Ejigbo", "", "Ejigbo", ""},
		{"Plot 456, Cadastral Zone A07, Wuse", "Plot 456, Cadastral Zone A07", "Wuse", "Federal Capital Territory"},
		{"Plot 7, Block 3, Lekki Gardens Estate, Ajah", "Plot 7, Block 3, Lekki Gardens Estate", "Ajah", "Lagos"},
		{"Block 4 Flat 2, Abesan Estate", "Block 4 Flat 2, Abesan Estate", "", ""},
		{"Old Lagos Road", "Old Lagos Road", "", ""},
		{"Ogbomoso", "", "Ogbomosho", "Oyo"},
		{"Ojodu Berger", "", "Ojodu", "Lagos"},
		{"Nkpor", "", "Nkpor", "Anambra"},
		{"Magboro", "", "Magboro", "Ogun"},
		{"Ijora Badia", "", "Ijora Badia", "Lagos"},
		{"10 Trans Amadi Road", "10 Trans Amadi Road", "Trans Amadi", "Rivers"},
		{"10 Trans Amadi Road, Port Harcourt", "10 Trans Amadi Road", "Trans Amadi", "Rivers"},
		{"15 Aba Road", "15 Aba Road", "", ""},
	} {
		ad, _ := ReadAddress(c.in)
		if ad.Street != c.street || ad.Area != c.area || ad.State != c.state {
			t.Errorf("%q: %+v, want %q %q %q", c.in, ad, c.street, c.area, c.state)
		}
	}
	if ad, ok := ReadAddressCued("ikeja"); !ok || ad.Area != "Ikeja" {
		t.Errorf("cued: %+v", ad)
	}
	for name, want := range map[string]bool{"Abuja": true, "Kano": true, "Ibadan": true, "Lekki": false} {
		if _, _, _, ok := City(name); ok != want {
			t.Errorf("City(%q) = %v", name, ok)
		}
	}
	if st, _, whole, _ := City("Abuja"); st != "Federal Capital Territory" || !whole {
		t.Errorf("Abuja: %q %v", st, whole)
	}
	if _, _, whole, _ := City("Ibadan"); whole {
		t.Errorf("Ibadan named for its state")
	}
}
