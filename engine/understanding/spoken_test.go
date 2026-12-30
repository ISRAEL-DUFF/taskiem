package understanding

import "testing"

func TestSpokenNumbers(t *testing.T) {
	for in, want := range map[string]string{
		"sold two rice and one beans six thousand five hundred":     "sold two rice and one beans 6500",
		"spent forty-five thousand on diesel":                       "spent 45000 on diesel",
		"spent forty five thousand naira on diesel":                 "spent 45000 naira on diesel",
		"Ada paid five k cash":                                      "Ada paid 5k cash",
		"Ada paid fifty k":                                          "Ada paid 50k",
		"the generator was one point two million":                   "the generator was 1200000",
		"a hundred and fifty naira":                                 "150 naira",
		"eleven thousand eleven thousand":                           "11000 11000",
		"five thousand six thousand":                                "5000 6000",
		"two hundred and fifty thousand":                            "250000",
		"twenty cartons of Peak milk came in":                       "20 cartons of Peak milk came in",
		"send to zero one two three four five six seven eight nine": "send to 0123456789",
		"room double five":                                          "room 55",
		"zero eight zero three, five five five, zero one four two":  "08035550142",
		"the big one":                      "the big one",
		"one two":                          "one two",
		"two five":                         "two five",
		"three thousand naira":             "3000 naira",
		"a thousand":                       "1000",
		"fifteen bags":                     "15 bags",
		"one beans and two rice":           "one beans and two rice",
		"five hundred":                     "500",
		"a man":                            "a man",
		"sold 2 rice 5k":                   "sold 2 rice 5k",
		"twenty-one, twenty-two":           "21, 22",
		"three hundred thousand":           "300000",
		"one million two hundred thousand": "1200000",
		// Review fixes: a thousand and a half, the hundreds left unsaid
		// before k, a list said with commas, a scale said twice.
		"spent one point five k on fuel":       "spent 1500 on fuel",
		"one point five k":                     "1500",
		"rent is two fifty k":                  "rent is 250k",
		"two fifty thousand":                   "250000",
		"one, two, three, four bags":           "one, two, three, four bags",
		"five thousand thousand":               "5000000",
		"zero eight zero three five five five": "0803555",
		"spent twelve k on diesel":             "spent 12k on diesel",
		// "Hundred" with no number before it (VT8).
		"the complete hundred and fifty thousand in cash": "the complete 150000 in cash",
		"the hundred thousand she brought":                "the 100000 she brought",
		"another hundred and twenty k":                    "another 120k",
		"thousand five hundred each":                      "1500 each",
		"5 hundred and fifty thousand":                    "5 hundred and 50000",
		"a few hundred and fifty naira":                   "a few hundred and 50 naira",
		"the hundred bags":                                "the hundred bags",
	} {
		if got := SpokenNumbers(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

func TestSpokenSpans(t *testing.T) {
	text := "spent two hundred and fifty thousand on rent and sold thirteen bags"
	got := SpokenSpans(text)
	if len(got) != 2 || text[got[0][0]:got[0][1]] != "two hundred and fifty thousand" || text[got[1][0]:got[1][1]] != "thirteen" {
		t.Fatalf("spans: %v", got)
	}
	// Thirteen is written as a figure (the engine does not read it as how
	// many); twelve stays a word (it does).
	if got := SpokenNumbers("thirteen bags and twelve cartons"); got != "13 bags and twelve cartons" {
		t.Errorf("thirteen: %q", got)
	}
	if SpokenSpans("sold 2 rice") != nil {
		t.Error("no number said in words")
	}
}
