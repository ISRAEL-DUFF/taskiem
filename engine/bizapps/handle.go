package bizapps

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/wdcheck"
)

// The word an app answers to: /gorro (spec §11). One owner on all of
// Taskiem, compared after folding, so a look-alike is the same word.

var handleRe = regexp.MustCompile(`^[a-z][a-z0-9]{2,19}$`)

// lookAlikes are characters read as another at a glance.
var lookAlikes = strings.NewReplacer("0", "o", "1", "l", "i", "l", "3", "e", "4", "a", "5", "s", "7", "t", "8", "b", "9", "g", "rn", "m", "vv", "w")

// FoldHandle is a handle as handles are compared: tone marks gone, letters
// small, look-alikes the same (g0rro is gorro).
func FoldHandle(h string) string {
	var b strings.Builder
	for _, r := range lang.Fold(h) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return lookAlikes.Replace(b.String())
}

// scares are words that promise, frighten or stand for a service that is
// nobody's own (§11.2, 3).
var scares = []string{
	"freemoney", "free", "money", "cash", "loan", "loans", "grant", "grants", "palliative", "giveaway", "promo", "winner", "bonus", "reward", "rewards",
	"bvn", "nin", "pin", "otp", "password", "efcc", "icpc", "police", "army", "court", "government", "federal", "nigeria", "president", "customs", "immigration",
	"support", "security", "secure", "verify", "verification", "official", "admin", "helpdesk", "customercare", "care", "agent", "taskiem", "taskiemapp", "taskiempay",
	"wallet", "bank", "banking", "account", "accounts", "app", "apps", "settings", "report", "remove", "update", "login", "signin", "signup", "you", "home",
}

// protected are organisations' names only they may use, each checked by a
// person at Taskiem (§11.2, 2). Not a list of every company there is: the
// ones a thief would reach for first. The rest is the reviewer's to see.
var protected = []string{
	// Banks and payment companies.
	"gtbank", "gtb", "gtco", "guarantytrust", "accessbank", "access", "zenith", "zenithbank", "uba", "firstbank", "fbn", "fcmb", "fidelity", "fidelitybank",
	"union", "unionbank", "sterling", "sterlingbank", "stanbic", "stanbicibtc", "ecobank", "wema", "wemabank", "alat", "polaris", "polarisbank", "keystone",
	"keystonebank", "providus", "providusbank", "jaiz", "jaizbank", "taj", "tajbank", "lotus", "lotusbank", "globus", "globusbank", "titan", "titantrust",
	"premiumtrust", "optimus", "parallex", "suntrust", "unity", "unitybank", "heritage", "citibank", "standardchartered", "signature", "signaturebank",
	"opay", "palmpay", "moniepoint", "kuda", "kudabank", "paystack", "flutterwave", "paga", "interswitch", "quickteller", "verve", "remita", "nibss", "bvnportal",
	"piggyvest", "cowrywise", "risevest", "bamboo", "chipper", "chippercash", "fairmoney", "carbon", "branch", "renmoney", "okash", "easemoni", "palmcredit",
	"visa", "mastercard", "paypal", "wise", "payoneer", "westernunion", "moneygram", "applepay", "googlepay", "cbn", "ndic", "fccpc", "firs", "pencom", "naicom",
	// Networks and billers.
	"mtn", "momo", "airtel", "glo", "globacom", "9mobile", "etisalat", "smile", "spectranet", "starlink", "dstv", "gotv", "multichoice", "startimes", "showmax",
	"ikedc", "ekedc", "aedc", "ibedc", "phed", "kedco", "jed", "eedc", "bedc", "nepa", "phcn", "lawma", "waec", "neco", "jamb", "nimc", "inec", "frsc", "nafdac", "nysc", "nhis", "lasg",
	// Names people trust everywhere.
	"google", "apple", "facebook", "meta", "whatsapp", "instagram", "telegram", "twitter", "tiktok", "youtube", "netflix", "microsoft", "amazon", "jumia", "konga",
	"jiji", "uber", "bolt", "indrive", "dhl", "fedex", "ups", "gigl", "chowdeck", "glovo", "payrolla",
}

var (
	scareFolds     = folds(scares)
	protectedFolds = folds(protected)
)

func folds(xs []string) map[string]bool {
	m := make(map[string]bool, len(xs))
	for _, x := range xs {
		m[FoldHandle(x)] = true
	}
	return m
}

// Protected reports whether a handle is an organisation's name that only
// that organisation may use.
func Protected(h string) bool { return protectedFolds[FoldHandle(h)] }

// HandleProblem says why a word cannot be any app's, in a sentence; "" when
// it can be. Whether it is taken is the database's to say.
func HandleProblem(h string) string {
	switch {
	case h == "":
		return "Choose the word people type, like /yourname."
	case !handleRe.MatchString(h):
		return "The word is 3 to 20 small letters and digits, starting with a letter."
	case wdcheck.ReservedCommand(h):
		return fmt.Sprintf("/%s is one of Taskiem's own words; choose another.", h)
	case scareFolds[FoldHandle(h)] || strings.Contains(FoldHandle(h), FoldHandle("taskiem")):
		return fmt.Sprintf("/%s would mislead people; choose your company's own name.", h)
	}
	return ""
}

// ReadHandle splits "/gorro save 5k" into its handle, the word after it and
// the rest; false when the words do not start with "/" and a word that
// could be a handle.
func ReadHandle(text string) (handle, rest string, ok bool) {
	t := strings.TrimSpace(text)
	if !strings.HasPrefix(t, "/") || strings.HasPrefix(t, "/ ") {
		return "", "", false
	}
	word, rest, _ := strings.Cut(strings.Join(strings.Fields(t[1:]), " "), " ")
	word = strings.ToLower(strings.TrimRight(word, ".,!?:;"))
	if !handleRe.MatchString(word) || wdcheck.ReservedCommand(word) || slices.Contains(OwnCommands, word) {
		return "", "", false
	}
	return word, rest, true
}
