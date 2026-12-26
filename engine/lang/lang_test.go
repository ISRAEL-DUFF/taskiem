package lang_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/israel-duff/taskiem/engine/lang"
)

// Every message English has must be in every catalogue file, with the same
// placeholders; a missing one would fall back to English at run time and
// be reported, but a shipped catalogue is complete.
func TestEveryEnglishMessageIsInEveryCatalogue(t *testing.T) {
	c, err := lang.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, info := range lang.All() {
		if c.File(info.Tag) == nil {
			t.Errorf("no catalogue for %s", info.Tag)
		}
	}
	for _, p := range c.Check() {
		t.Errorf("%s", p)
	}
	if len(c.IDs()) < 100 {
		t.Errorf("only %d messages", len(c.IDs()))
	}
}

func TestMissingMessageFallsBackToEnglishAndIsReported(t *testing.T) {
	en := &lang.File{Language: lang.EN, Reviewed: true, Messages: map[string]lang.Entry{
		"a.hello": {Text: "Hello {name}.", Reviewed: true}, "a.bye": {Text: "Goodbye.", Reviewed: true}}}
	yo := &lang.File{Language: lang.YO, Messages: map[string]lang.Entry{"a.hello": {Text: "Ẹ n lẹ́ {name}."}, "a.extra": {Text: "x"}}}
	c, err := lang.FromFiles(en, yo)
	if err != nil {
		t.Fatal(err)
	}
	var reported []string
	c.SetOnMissing(func(tag lang.Tag, id string) { reported = append(reported, string(tag)+"/"+id) })
	if got := c.Text(lang.YO, "a.hello", "name", "Ade"); got != "Ẹ n lẹ́ Ade." {
		t.Errorf("translated: %q", got)
	}
	for range 3 {
		if got := c.Text(lang.YO, "a.bye"); got != "Goodbye." {
			t.Errorf("fallback: %q", got)
		}
	}
	if !slices.Equal(reported, []string{"yo/a.bye"}) || !slices.Equal(c.Missing(), []string{"yo/a.bye"}) {
		t.Errorf("reported once: %v %v", reported, c.Missing())
	}
	// A language with no file at all falls back too.
	if got := c.Text(lang.HA, "a.bye"); got != "Goodbye." {
		t.Errorf("no file: %q", got)
	}
	// An id English lacks shows as itself.
	if got := c.Text(lang.YO, "a.nope"); got != "a.nope" {
		t.Errorf("unknown id: %q", got)
	}
	probs := map[string]bool{}
	for _, p := range c.Check() {
		probs[string(p.Language)+"/"+p.ID+"/"+p.Kind] = true
	}
	for _, want := range []string{"yo/a.bye/missing", "yo/a.extra/extra", "pcm/*/missing"} {
		if !probs[want] {
			t.Errorf("Check missed %s: %v", want, probs)
		}
	}
	yo.Messages["a.hello"] = lang.Entry{Text: "Ẹ n lẹ́ {orukọ}."}
	found := false
	for _, p := range c.Check() {
		found = found || p.ID == "a.hello" && p.Kind == "placeholders"
	}
	if !found {
		t.Error("a changed placeholder was not caught")
	}
}

// Drafts are drafts: a file or an entry is reviewed only by a named native
// speaker (docs/languages.md), and nothing outside English claims review
// by default.
func TestDraftsAreMarkedUnreviewed(t *testing.T) {
	c := lang.Default()
	words, err := lang.LoadWords()
	if err != nil {
		t.Fatal(err)
	}
	for _, info := range lang.All() {
		if info.Tag == lang.EN {
			continue
		}
		f := c.File(info.Tag)
		anyReviewed := f.Reviewed
		for id, e := range f.Messages {
			if e.Reviewed {
				anyReviewed = true
			}
			if f.Reviewed && !e.Reviewed {
				t.Errorf("%s is marked reviewed but %s is not", info.Tag, id)
			}
		}
		if anyReviewed && len(f.Reviewers) == 0 {
			t.Errorf("%s: entries marked reviewed with no reviewer named", info.Tag)
		}
		if !f.Reviewed && !strings.Contains(f.Status, "DRAFT") {
			t.Errorf("%s: an unreviewed catalogue must say DRAFT in its status", info.Tag)
		}
		if w := words[info.Tag]; w == nil || !w.Reviewed && !strings.Contains(w.Status, "DRAFT") {
			t.Errorf("%s: word lists missing or not marked as a draft", info.Tag)
		}
		if c.Reviewed(info.Tag, "lang.switched") != (f.Reviewed || f.Messages["lang.switched"].Reviewed) {
			t.Errorf("%s: Reviewed disagrees with the file", info.Tag)
		}
	}
}

// Reply buttons hold 20 characters; USSD screens and SMS carry ASCII, and
// Taskiem's own texts there must fit a 160-character screen.
func TestChannelLimits(t *testing.T) {
	c := lang.Default()
	for _, info := range lang.All() {
		for _, id := range c.IDs() {
			text := c.Text(info.Tag, id)
			switch {
			case strings.HasPrefix(id, "button."):
				if n := utf8.RuneCountInString(text); n > 20 {
					t.Errorf("%s %s: %d characters (max 20): %q", info.Tag, id, n, text)
				}
			case strings.HasPrefix(id, "ussd.") || strings.HasPrefix(id, "sms."):
				a := lang.ASCII(strings.ReplaceAll(text, "{reference}", "ABCDEF12"))
				if len(a) > 160 {
					t.Errorf("%s %s: %d characters on a screen: %q", info.Tag, id, len(a), a)
				}
				for _, r := range a {
					if r < 0x20 || r > 0x7e {
						t.Errorf("%s %s: %q is not plain ASCII", info.Tag, id, a)
						break
					}
				}
			}
		}
	}
}

// Every message id the API sends exists in English.
func TestEveryIDTheAPIUsesExists(t *testing.T) {
	c := lang.Default()
	files, _ := filepath.Glob("../../api/*.go")
	if len(files) < 10 {
		t.Fatalf("api sources not found: %v", files)
	}
	idRe := regexp.MustCompile(`"([a-z]+\.[a-z_.]*[a-z_])"`)
	use := regexp.MustCompile(`\bc\.t\(|\btr\(|ussdMsg \+ "`)
	seen := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(raw), "\n") {
			if !use.MatchString(line) {
				continue
			}
			for _, m := range idRe.FindAllStringSubmatch(line, -1) {
				id := m[1]
				if strings.HasSuffix(id, "_") || strings.Count(id, ".") == 0 { // a prefix completed at run time
					continue
				}
				seen++
				if !c.Has(id) {
					t.Errorf("%s:%d: message %q is not in en.json", filepath.Base(f), i+1, id)
				}
			}
		}
	}
	// Ids built at run time.
	for _, id := range []string{"wa.handoff.approve", "wa.handoff.reject", "wa.form.pin_approve", "wa.form.pin_reject",
		"wa.table.hint.date", "wa.table.hint.datetime", "wa.table.hint.phone", "wa.table.hint.email", "wa.table.hint.json",
		"run.status.completed", "run.status.failed", "run.status.needs_reconciliation", "run.status.running", "run.status.waiting",
		"run.status.queued", "run.status.cancelled", "approval.status.open", "approval.status.approved", "approval.status.rejected",
		"approval.status.expired", "approval.status.cancelled",
		"wa.shop.ask_name", "wa.shop.ask_tagline", "wa.shop.ask_area", "wa.shop.ask_hours", "wa.shop.ask_photo", "wa.shop.kind.enquiry", "wa.shop.kind.callback",
		"wa.shop.status.received", "wa.shop.status.awaiting_payment", "wa.shop.status.paid", "wa.shop.status.accepted", "wa.shop.status.price_changed",
		"wa.shop.status.declined", "wa.shop.status.refund_due", "wa.shop.status.refunded", "wa.shop.status.expired", "wa.shop.status.cancelled",
		"wa.shop.status.completed", "wa.shop.status.no_show",
		"payroll.change.done.approved", "payroll.change.done.approved_by", "payroll.change.done.approved_by_in", "payroll.change.done.rejected",
		"payroll.change.done.rejected_by", "payroll.change.done.rejected_by_in", "payroll.change.stale.approved", "payroll.change.stale.approved_by",
		"payroll.change.stale.approved_by_in", "payroll.change.stale.rejected", "payroll.change.stale.rejected_by", "payroll.change.stale.rejected_by_in",
		"payroll.change.done.replaced", "payroll.change.stale.replaced",
		"wa.approval.closed_accepted", "wa.approval.closed_declined", "wa.approval.closed_approved", "wa.approval.closed_rejected"} {
		if !c.Has(id) {
			t.Errorf("%s is not in en.json", id)
		}
	}
	if seen < 100 {
		t.Errorf("only %d uses found; the scan is broken", seen)
	}
}

func TestFoldAndASCII(t *testing.T) {
	cases := map[string]string{"Ẹ jọ̀wọ́!": "e jowo", "  KÍ   ni?? ": "ki ni", "Ƙi ɗaya": "ki daya", "Gịnị dara": "gini dara", "na’am": "na'am"}
	for in, want := range cases {
		if got := lang.Fold(in); got != want {
			t.Errorf("Fold(%q) = %q, want %q", in, got, want)
		}
	}
	if got := lang.ASCII("Ìbéèrè Ƙi ₦500 • Ọ dị mma"); got != "Ibeere Ki N500 - O di mma" {
		t.Errorf("ASCII: %q", got)
	}
}

func TestParseListAndFind(t *testing.T) {
	got, err := lang.ParseList(" yo, PCM ,yo")
	if err != nil || !slices.Equal(got, []lang.Tag{lang.EN, lang.YO, lang.PCM}) {
		t.Fatalf("%v %v", got, err)
	}
	if got, _ := lang.ParseList(""); !slices.Equal(got, []lang.Tag{lang.EN}) {
		t.Fatalf("empty: %v", got)
	}
	if _, err := lang.ParseList("yo,fr"); err == nil {
		t.Fatal("fr accepted")
	}
	for name, want := range map[string]lang.Tag{"Yorùbá": lang.YO, "yoruba": lang.YO, "pidgin": lang.PCM, "Naija": lang.PCM, "hausa": lang.HA, "IG": lang.IG, "english": lang.EN} {
		if i, ok := lang.Find(name); !ok || i.Tag != want {
			t.Errorf("Find(%q) = %v %v", name, i.Tag, ok)
		}
	}
	if _, ok := lang.Find("klingon"); ok {
		t.Error("klingon found")
	}
}

func TestMatchIntent(t *testing.T) {
	all := []lang.Tag{lang.EN}
	cases := []struct {
		text string
		tags []lang.Tag
		want lang.Intent
		arg  string
	}{
		// English is unchanged from the commands in docs/whatsapp.md.
		{"Help", all, lang.IntentHelp, ""},
		{"What failed today?", all, lang.IntentStatus, ""},
		{"approvals", all, lang.IntentApprovals, ""},
		{"stop", all, lang.IntentCancel, ""},
		{"Yes", all, lang.IntentYes, ""},
		{"run Payroll Run", all, lang.IntentRun, "Payroll Run"},
		{"start", all, lang.IntentHelp, ""},
		{"start salary reminders", all, lang.IntentRun, "salary reminders"},
		{"switch acme", all, lang.IntentSwitch, "acme"},
		{"organisations", all, lang.IntentSwitch, ""},
		{"language yoruba", all, lang.IntentLanguage, "yoruba"},
		// Data tables: the list, a row to add, a search.
		{"tables", all, lang.IntentTables, ""},
		{"my tables", all, lang.IntentTables, ""},
		{"add to customers", all, lang.IntentAdd, "customers"},
		{"Add Debtors", all, lang.IntentAdd, "Debtors"},
		{"add", all, lang.IntentAdd, ""},
		{"find debtors Ada", all, lang.IntentFind, "debtors Ada"},
		{"look up customers phone:0801", all, lang.IntentFind, "customers phone:0801"},
		{"abeg put am for debtors", []lang.Tag{lang.PCM, lang.EN}, lang.IntentAdd, "debtors"},
		{"tables wey i get", []lang.Tag{lang.PCM, lang.EN}, lang.IntentTables, ""},
		{"ƙara a debtors", []lang.Tag{lang.HA, lang.EN}, lang.IntentAdd, "debtors"},
		{"chọọ na debtors Ada", []lang.Tag{lang.IG, lang.EN}, lang.IntentFind, "debtors Ada"},
		{"wá nínú debtors Ada", []lang.Tag{lang.YO, lang.EN}, lang.IntentFind, "debtors Ada"},
		// The person's language first, English still understood.
		{"abeg run payroll", []lang.Tag{lang.PCM, lang.EN}, lang.IntentRun, "payroll"},
		// Fronts (fronts F4): the list, adding one, switching one, its orders.
		{"fronts", all, lang.IntentFronts, ""},
		{"my fronts", []lang.Tag{lang.PCM, lang.EN}, lang.IntentFronts, ""},
		{"make new front Snacks", []lang.Tag{lang.PCM, lang.EN}, lang.IntentAddFront, "Snacks"},
		{"orders for Snacks", []lang.Tag{lang.PCM, lang.EN}, lang.IntentOrders, "Snacks"},
		{"off front Snacks", []lang.Tag{lang.PCM, lang.EN}, lang.IntentFrontOff, "Snacks"},
		{"fi front kún Ìpanu", []lang.Tag{lang.YO, lang.EN}, lang.IntentAddFront, "Ìpanu"},
		{"tan front Ìpanu", []lang.Tag{lang.YO, lang.EN}, lang.IntentFrontOn, "Ìpanu"},
		{"kunna front Abinci", []lang.Tag{lang.HA, lang.EN}, lang.IntentFrontOn, "Abinci"},
		{"ƙara front Abinci", []lang.Tag{lang.HA, lang.EN}, lang.IntentAddFront, "Abinci"},
		{"gbanyụọ front Nri", []lang.Tag{lang.IG, lang.EN}, lang.IntentFrontOff, "Nri"},
		{"tinye front Nri", []lang.Tag{lang.IG, lang.EN}, lang.IntentAddFront, "Nri"},
		// A One product page (forms that sell §7), "add a page for …".
		{"add a page for Ear cleaner", all, lang.IntentSellOnPage, "Ear cleaner"},
		{"abeg make page for Ear cleaner 1 for 25k", []lang.Tag{lang.PCM, lang.EN}, lang.IntentSellOnPage, "Ear cleaner 1 for 25k"},
		{"yi shafi don Man shafawa", []lang.Tag{lang.HA, lang.EN}, lang.IntentSellOnPage, "Man shafawa"},
		{"ṣe ojú-ìwé fún Ọṣẹ dúdú", []lang.Tag{lang.YO, lang.EN}, lang.IntentSellOnPage, "Ọṣẹ dúdú"},
		{"mee peeji maka Ude", []lang.Tag{lang.IG, lang.EN}, lang.IntentSellOnPage, "Ude"},
		{"wetin fail today", []lang.Tag{lang.PCM, lang.EN}, lang.IntentStatus, ""},
		{"status", []lang.Tag{lang.PCM, lang.EN}, lang.IntentStatus, ""},
		{"Fagilé", []lang.Tag{lang.YO, lang.EN}, lang.IntentCancel, ""},
		{"bẹ́ẹ̀ni", []lang.Tag{lang.YO, lang.EN}, lang.IntentYes, ""},
		{"beeni", []lang.Tag{lang.YO, lang.EN}, lang.IntentYes, ""}, // typed without accents
		{"fara biyan albashi", []lang.Tag{lang.HA, lang.EN}, lang.IntentRun, "biyan albashi"},
		{"a'a", []lang.Tag{lang.HA, lang.EN}, lang.IntentNo, ""},
		{"kagbuo", []lang.Tag{lang.IG, lang.EN}, lang.IntentCancel, ""},
		{"asụsụ hausa", []lang.Tag{lang.IG, lang.EN}, lang.IntentLanguage, "hausa"},
		// The storefront and publishing, in every language (N6).
		{"àwọn àṣẹ mi", []lang.Tag{lang.YO, lang.EN}, lang.IntentOrders, ""},
		{"ti ṣetán AK-7QX2M4", []lang.Tag{lang.YO, lang.EN}, lang.IntentReady, "AK-7QX2M4"},
		{"rufe shagona today", []lang.Tag{lang.HA, lang.EN}, lang.IntentCloseShop, "today"},
		{"mepee ụlọ ahịa m", []lang.Tag{lang.IG, lang.EN}, lang.IntentOpenShop, ""},
		{"wetin people order", []lang.Tag{lang.PCM, lang.EN}, lang.IntentOrders, ""},
		{"publish Visitors log", all, lang.IntentPublish, "Visitors log"},
		{"my page", all, lang.IntentMyPage, ""},
		// Invoices and the money log (T8); English's are the API's own.
		{"ìwé owó Ada 25,000 fún ìrẹsì", []lang.Tag{lang.YO, lang.EN}, lang.IntentInvoice, "Ada 25,000 fún ìrẹsì"},
		{"abeg send bill give Chi 10k", []lang.Tag{lang.PCM, lang.EN}, lang.IntentInvoice, "Chi 10k"},
		{"Takardar Kudi Musa 3000", []lang.Tag{lang.HA, lang.EN}, lang.IntentInvoice, "Musa 3000"},
		{"emefuru m 12,000 maka diesel", []lang.Tag{lang.IG, lang.EN}, lang.IntentExpense, "12,000 maka diesel"},
		{"kuɗi ya fita 3000", []lang.Tag{lang.HA, lang.EN}, lang.IntentCashOut, "3000"},
		{"owo wole 20000", []lang.Tag{lang.YO, lang.EN}, lang.IntentCashIn, "20000"},
		{"invoice Ada 25000", []lang.Tag{lang.YO, lang.EN}, lang.IntentNone, ""},
		{"ìwé owó Ada 25000", all, lang.IntentNone, ""},
		// A table made in chat (decision 0060, R3).
		{"new table", all, lang.IntentNewTable, ""},
		{"new table Debtors", all, lang.IntentNewTable, "Debtors"},
		{"tábìlì tuntun Àwọn olùpèsè", []lang.Tag{lang.YO, lang.EN}, lang.IntentNewTable, "Àwọn olùpèsè"},
		{"sabon tebur", []lang.Tag{lang.HA, lang.EN}, lang.IntentNewTable, ""},
		// Another language's words mean nothing unless it is that person's.
		{"fagilé", all, lang.IntentNone, ""},
		{"please pay salaries every friday", all, lang.IntentNone, ""},
	}
	for _, c := range cases {
		m, ok := lang.MatchIntent(c.text, c.tags)
		if m.Intent != c.want || ok != (c.want != lang.IntentNone) || m.Arg != c.arg {
			t.Errorf("%q in %v: %+v %v, want %s %q", c.text, c.tags, m, ok, c.want, c.arg)
		}
	}
}

// A word that means one thing in English must not mean another in a
// draft list (people mix English in).
func TestWordListsDoNotContradictEnglish(t *testing.T) {
	words, err := lang.LoadWords()
	if err != nil {
		t.Fatal(err)
	}
	for tag, w := range words {
		if tag == lang.EN {
			continue
		}
		for intent, ps := range w.Phrases {
			for _, p := range ps {
				if m, ok := lang.MatchIntent(p, []lang.Tag{lang.EN}); ok && m.Intent != intent {
					t.Errorf("%s: %q is %s, but %s in English", tag, p, intent, m.Intent)
				}
			}
		}
	}
}

func TestDetect(t *testing.T) {
	on := []lang.Tag{lang.EN, lang.PCM, lang.YO, lang.HA, lang.IG}
	cases := map[string]lang.Tag{
		"Abeg wetin dey happen for my account?":           lang.PCM,
		"Ẹ jọ̀wọ́, kí ni mo lè ṣe lónìí?":                 lang.YO,
		"Sannu, don Allah ina son taimako":                lang.HA,
		"Biko, kedu ihe m nwere ike ime taa?":             lang.IG,
		"Please send salary reminders to staff on Friday": lang.EN,
		"yes":  lang.EN,
		"ok":   lang.EN,
		"help": lang.EN,
	}
	for text, want := range cases {
		if got, _ := lang.Detect(text, on); got != want {
			t.Errorf("Detect(%q) = %s, want %s", text, got, want)
		}
	}
	// Only languages that are on are detected.
	if got, ok := lang.Detect("Abeg wetin dey happen for my account?", []lang.Tag{lang.EN, lang.YO}); ok || got != lang.EN {
		t.Errorf("detected a language that is off: %s", got)
	}
}

// The gate's text test for chat (no-technical-steps, Appendix C): no
// message a person reads in WhatsApp, Telegram, USSD or SMS uses the words
// an owner never sees. Placeholders ({cron}) are values, not words.
func TestMessagesUseNoTechnicalWords(t *testing.T) {
	glossary := []*regexp.Regexp{regexp.MustCompile(`\bJSON\b`), regexp.MustCompile(`(?i)\bschemas?\b`), regexp.MustCompile(`wd/v1|wd-test`),
		regexp.MustCompile(`(?i)\bexpressions?\b`), regexp.MustCompile(`\bCEL\b`), regexp.MustCompile(`(?i)\bcron\b`), regexp.MustCompile(`(?i)\bkobo\b`),
		regexp.MustCompile(`(?i)\btokens?\b`), regexp.MustCompile(`(?i)\bwebhooks?\b`), regexp.MustCompile(`\bHMAC\b`), regexp.MustCompile(`(?i)\bendpoints?\b`),
		regexp.MustCompile(`(?i)\bpayloads?\b`), regexp.MustCompile(`(?i)\bAPI keys?\b`), regexp.MustCompile(`secret_key|trigger\.body|=steps|/steps/`),
		regexp.MustCompile(`(?i)\bstep id\b`), regexp.MustCompile(`\bnull\b|\bundefined\b`), regexp.MustCompile(`\b(status|HTTP) [1-5]\d\d\b`)}
	placeholder := regexp.MustCompile(`\{[a-z_]+\}`)
	// The one exception: a prepaid meter's token, as people and discos say
	// it (bills-airtime.md, Settled with the founder; Appendix C), in the
	// message that gives it only.
	electricityToken := map[string]bool{"wa.bill.result.token": true}
	f := lang.Default().File(lang.EN)
	for id, e := range f.Messages {
		text := placeholder.ReplaceAllString(e.Text, "")
		for _, g := range glossary {
			if g.String() == `(?i)\btokens?\b` && electricityToken[id] {
				continue
			}
			if g.MatchString(text) {
				t.Errorf("%s says %q: %q", id, g.FindString(text), e.Text)
			}
		}
	}
}

// DetectAny is also sure of plain English, and never of a Pidgin message
// that happens to use English words.
func TestDetectAny(t *testing.T) {
	on := []lang.Tag{lang.EN, lang.PCM, lang.YO, lang.HA, lang.IG}
	for text, want := range map[string]struct {
		tag  lang.Tag
		sure bool
	}{
		"Please, what is the price of rice today?":       {lang.EN, true},
		"Abeg how much is the rice?":                     {lang.EN, false},
		"Abeg wetin dey happen for my account?":          {lang.PCM, true},
		"ok":                                             {lang.EN, false},
		"Ẹ jọ̀wọ́, kí ni mo lè ṣe lónìí?":                {lang.YO, true},
		"I would like to know where the shop is, thanks": {lang.EN, true},
	} {
		if got, sure := lang.DetectAny(text, on); got != want.tag || sure != want.sure {
			t.Errorf("DetectAny(%q) = %s %v, want %s %v", text, got, sure, want.tag, want.sure)
		}
	}
}

// The answers to how a purchase line is treated, typed or spoken
// (what-a-business-buys §6): the longest words first, what follows them as
// the rest, the person's language first and English always; every
// language has words for each answer.
func TestMatchTreat(t *testing.T) {
	for _, c := range []struct {
		text string
		tags []lang.Tag
		want lang.TreatAnswer
		rest string
	}{
		{"keep track of it, machines", []lang.Tag{lang.EN}, lang.TreatTrack, "machines"},
		{"Keep track of it", []lang.Tag{lang.EN}, lang.TreatTrack, ""},
		{"track", []lang.Tag{lang.EN}, lang.TreatTrack, ""},
		{"add to stock", []lang.Tag{lang.EN}, lang.TreatStock, ""},
		{"add to stock, ankara fabric", []lang.Tag{lang.EN}, lang.TreatStock, "ankara fabric"},
		{"Just record it.", []lang.Tag{lang.EN}, lang.TreatRecord, ""},
		{"just record it, Staff welfare", []lang.Tag{lang.EN}, lang.TreatRecord, "Staff welfare"},
		{"no label", []lang.Tag{lang.EN}, lang.TreatNoLabel, ""},
		{"another", []lang.Tag{lang.EN}, lang.TreatAnother, ""},
		{"dey track am, machines", []lang.Tag{lang.PCM, lang.EN}, lang.TreatTrack, "machines"},
		{"fi si oja", []lang.Tag{lang.YO, lang.EN}, lang.TreatStock, ""}, // typed without tone marks
		{"keep track", []lang.Tag{lang.HA, lang.EN}, lang.TreatTrack, ""},
		{"machines", []lang.Tag{lang.EN}, "", ""},
		{"trackers", []lang.Tag{lang.EN}, "", ""},
	} {
		got, rest, ok := lang.MatchTreat(c.text, c.tags)
		if got != c.want || rest != c.rest || ok != (c.want != "") {
			t.Errorf("%q: %q %q %v, want %q %q", c.text, got, rest, ok, c.want, c.rest)
		}
	}
	words, err := lang.LoadWords()
	if err != nil {
		t.Fatal(err)
	}
	for tag, w := range words {
		for _, a := range lang.TreatAnswers {
			if len(w.Treat[a]) == 0 {
				t.Errorf("%s has no words for %s", tag, a)
			}
		}
	}
}

// A translation still in English is caught unless it says it is the same
// on purpose (build-plan-gaps H8).
func TestEnglishLeftInATranslationIsCaught(t *testing.T) {
	en := &lang.File{Language: lang.EN, Reviewed: true, Messages: map[string]lang.Entry{
		"a.save": {Text: "Save", Reviewed: true}, "a.left": {Text: "Saved {name}.", Reviewed: true}}}
	pcm := &lang.File{Language: lang.PCM, Messages: map[string]lang.Entry{
		"a.save": {Text: "Save", Same: true}, "a.left": {Text: "Saved {name}."}}}
	c, err := lang.FromFiles(en, pcm)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range c.Check() {
		if p.Language == lang.PCM && p.Kind == "english" {
			got = append(got, p.ID)
		}
	}
	if !slices.Equal(got, []string{"a.left"}) {
		t.Errorf("english left: %v", got)
	}
}

// A prepaid meter's token is called a token in every language, as people
// and discos say it (bills-airtime.md, Settled with the founder): never a
// "meter code".
func TestElectricityTokenIsATokenInEveryLanguage(t *testing.T) {
	for _, tag := range []lang.Tag{lang.EN, lang.PCM, lang.HA, lang.IG, lang.YO} {
		e, ok := lang.Default().File(tag).Messages["wa.bill.result.token"]
		if !ok {
			t.Errorf("%s has no wa.bill.result.token", tag)
			continue
		}
		if !strings.Contains(e.Text, "Token") || !strings.Contains(e.Text, "{token}") || !strings.Contains(e.Text, "{units}") ||
			strings.Contains(strings.ToLower(e.Text), "mita") || strings.Contains(strings.ToLower(e.Text), "mítà") {
			t.Errorf("%s says the token as %q", tag, e.Text)
		}
	}
}

// What money in was, in words (docs/spec/money-in-not-for-an-invoice.md
// §3.5): after lead words or without them, the longest words winning,
// what follows as typed.
func TestMatchMoneyIn(t *testing.T) {
	for _, tc := range []struct {
		text string
		tags []lang.Tag
		want lang.MoneyInAnswer
		rest string
	}{
		{"that was my money", []lang.Tag{lang.EN}, lang.MoneyOwner, ""},
		{"Loan from Ade", []lang.Tag{lang.EN}, lang.MoneyLoan, "from Ade"},
		{"it's a sale with no invoice", []lang.Tag{lang.EN}, lang.MoneySale, ""},
		{"not for an invoice", []lang.Tag{lang.EN}, lang.MoneyNotForInvoice, ""},
		{"sent by mistake, send it back", []lang.Tag{lang.EN}, lang.MoneyNotOurs, "send it back"},
		{"transfer from my account at GTBank", []lang.Tag{lang.EN}, lang.MoneyOwnTransfer, "at GTBank"},
		{"na my money", []lang.Tag{lang.PCM, lang.EN}, lang.MoneyOwner, ""},
		{"ó jẹ́ owó mi", []lang.Tag{lang.YO, lang.EN}, lang.MoneyOwner, ""},
		{"bashi", []lang.Tag{lang.HA, lang.EN}, lang.MoneyLoan, ""},
		{"njehie", []lang.Tag{lang.IG, lang.EN}, lang.MoneyNotOurs, ""},
	} {
		got, rest, ok := lang.MatchMoneyIn(tc.text, tc.tags)
		if !ok || got != tc.want || rest != tc.rest {
			t.Errorf("%q: %q %q %v", tc.text, got, rest, ok)
		}
	}
	for _, text := range []string{"thanks", "till", "was it", "my"} {
		if got, _, ok := lang.MatchMoneyIn(text, []lang.Tag{lang.EN}); ok {
			t.Errorf("%q read as %q", text, got)
		}
	}
}

func TestMatchOrderYes(t *testing.T) {
	tags := []lang.Tag{lang.PCM, lang.EN}
	for _, yes := range []string{"YES", "yes please", "Yes, please.", "ok", "Okay!", "confirm", "Ok thank you", "please confirm", "abeg confam", "👍", "Yes o"} {
		if !lang.MatchOrderYes(yes, tags) {
			t.Errorf("%q is a yes", yes)
		}
	}
	for _, not := range []string{"", "no", "yes but make it 3", "ok what about delivery?", "go", "run it", "please", "is it confirmed", "2 more"} {
		if lang.MatchOrderYes(not, tags) {
			t.Errorf("%q is not a yes", not)
		}
	}
	if !lang.MatchOrderYes("Bẹ́ẹ̀ ni", []lang.Tag{lang.YO, lang.EN}) || lang.MatchOrderYes("bẹ́ẹ̀ ni", []lang.Tag{lang.EN}) {
		t.Error("Yoruba's yes in Yoruba only")
	}
}

// TestMatchMyOrders: a customer's "my orders" (docs/spec/invoices-and-
// money-log.md §6.9) in every language's list, in any case, with or
// without its accents, a question mark or a polite word; anything more is
// not it, and each language has its words.
func TestMatchMyOrders(t *testing.T) {
	ws, err := lang.LoadWords()
	if err != nil {
		t.Fatal(err)
	}
	for _, tag := range []lang.Tag{lang.EN, lang.PCM, lang.YO, lang.IG, lang.HA} {
		if w := ws[tag]; w == nil || len(w.MyOrders) == 0 {
			t.Errorf("%s has no my_orders words", tag)
		}
	}
	for _, yes := range []string{"my orders", "My Orders", "orders", "Receipts?", "receipts.", "abeg my orders", "please show me my orders", "my order dem",
		"àwọn ọjà mi", "awon oja mi", "ihe m zụrụ", "ihe m zuru", "odar ta", "rasit ɗina", "my invoices!"} {
		if !lang.MatchMyOrders(yes) {
			t.Errorf("%q asks for their orders", yes)
		}
	}
	for _, no := range []string{"", "order", "my orders are late", "orders for tomorrow", "send receipt for INV-0001", "stop", "menu", "hi"} {
		if lang.MatchMyOrders(no) {
			t.Errorf("%q does not ask for their orders", no)
		}
	}
}
