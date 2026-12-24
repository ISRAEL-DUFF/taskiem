package api

import "testing"

// What "deliver … to @place" says: the things, how many, from whom.
func TestReadDeliverItems(t *testing.T) {
	for in, want := range map[string]deliverAsk{
		"deliver 2 bags of rice to @ade":                              {"2 bags of rice", "", "ade", ""},
		"Delivery 2 bags of Big Bull Rice to @ade":                    {"2 bags of Big Bull Rice", "", "ade", ""},
		"Delivery two 2 bags of Big Bull Rice to @ade":                {"2 bags of Big Bull Rice", "", "ade", ""},
		"please deliver two bags of rice to @ade.":                    {"2 bags of rice", "", "ade", ""},
		"deliver a bag of rice and three cartons of indomie to @ade":  {"1 bag of rice and 3 cartons of indomie", "", "ade", ""},
		"deliver 2 bags of rice from Mama Nkechi Foods to @ade":       {"2 bags of rice", "@Mama Nkechi Foods", "ade", ""},
		"deliver 2 bags of rice from @Mama Nkechi Foods to @ade":      {"2 bags of rice", "@Mama Nkechi Foods", "ade", ""},
		"deliver 2 bags of rice from @A and 3 blocks from @B to @ade": {"2 bags of rice", "@A and 3 blocks from @B", "ade", ""},
		"deliver 2 bags of rice to @ade oshodi":                       {"2 bags of rice", "", "ade", "oshodi"},
		"deliver 2 bags of rice to @ade's Market Road.":               {"2 bags of rice", "", "ade", "Market Road"},
	} {
		if got, ok := readDeliverItems(in); !ok || got != want {
			t.Errorf("%q: %+v %v, want %+v", in, got, ok, want)
		}
	}
	for _, in := range []string{
		"deliver P-7QX4KD to @warehouse", "deliver order P-7QX4KD to @warehouse", "deliver the goods to @ade", "deliver to @ade",
		"send 20k to @ade", "deliver TK-A1B2C3 to @ade", "deliver 2 bags of rice to Ade", "delivery fee is 2k", "did you deliver 2 bags to @ade?",
	} {
		if got, ok := readDeliverItems(in); ok {
			t.Errorf("%q read: %+v", in, got)
		}
	}
}
