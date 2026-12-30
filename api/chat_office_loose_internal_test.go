package api

import "testing"

// What is said with words around it, the time first, a reason after it or
// in Pidgin (VT7), is read as the same thing said plainly; what is left
// out is never something to be done or recorded.
func TestOfficeWide(t *testing.T) {
	world := everydayWorld{has: func(name string) bool { return name == "rice" || name == "indomie" }}
	aside := func(s string) bool { return officeAside(s, world) }
	has := func(said string, want func(officeSaid) bool) bool {
		for _, n := range readOfficeWide(said, aside) {
			if want(n) {
				return true
			}
		}
		return false
	}
	for said, want := range map[string]officeSaid{
		"Every Monday by eight, Tunde should sweep the front of the shop":         {Do: officeTask, Who: "Tunde", What: "sweep the front of the shop Every Monday at 8"},
		"Um, abeg make Tunde wash the bottles":                                    {Do: officeTask, Who: "Tunde", What: "wash the bottles"},
		"There's bread coming this afternoon, let Tunde be the one to receive it": {Do: officeTask, Who: "Tunde", What: "There's bread coming this afternoon: receive it"},
		"Make Kemi dey balance the cash book":                                     {Do: officeTask, Who: "Kemi", What: "balance the cash book"},
		"Oga, I don finish the garri arrangement wey you give me":                 {Do: officeDone, What: "garri arrangement"},
		"That rice offloading, I don do am finish":                                {Do: officeDone, What: "rice offloading"},
		"Stop that salary reminders for now, we don pay everybody":                {Do: officeEnd, What: "salary reminders"},
		"Tunde worked hard, give am extra ten thousand":                           {Do: officePay, Who: "Tunde"},
		"Remove two thousand from Kemi pay, she break one crate":                  {Do: officePay, Who: "Kemi"},
		"Good morning, I just reach shop now":                                     {Do: officeSay},
		"I just employed one new girl, how I go take put am here?":                {Do: officeHow},
		"Forward our shop address to Ngozi, she's lost again":                     {Do: officeShare, Who: "Ngozi"},
		"Make another list, call it things to buy":                                {Do: officeListNew, What: "things to buy"},
	} {
		if !has(said, func(n officeSaid) bool {
			return n.Do == want.Do && (want.Who == "" || n.Who == want.Who) && (want.What == "" || n.What == want.What)
		}) {
			t.Errorf("%q: %+v, want %+v", said, readOfficeWide(said, aside), want)
		}
	}
	// Two things said, or a figure: neither is left out.
	for _, said := range []string{
		"clock me in, sold 2 bags of rice for 90,000 cash", "I just reach shop, indomie don finish", "I'm closing for the day, we made 112,000",
		"every month, clock me in",
	} {
		if has(said, func(n officeSaid) bool { return n.Say == "clock in" || n.Say == "clock out" }) {
			t.Errorf("%q: a part of it is lost: %+v", said, readOfficeWide(said, aside))
		}
	}
	// What is none of the office's.
	for _, said := range []string{"The fire certificate, e don expire", "This work no easy at all today, my leg dey pain me", "This customer dey remind me of my late uncle"} {
		for _, n := range readOfficeWide(said, aside) {
			if n.Sure {
				t.Errorf("%q taken for %+v", said, n)
			}
		}
	}
}
