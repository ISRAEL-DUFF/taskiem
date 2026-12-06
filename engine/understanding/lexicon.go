package understanding

// The words the readers know, folded and with shorthand spelt out
// (normalise.go). English, Pidgin, Yoruba, Hausa and Igbo: the four
// languages' words are drafts, as engine/lang's are, until a native
// speaker reviews them (docs/languages.md).

func set(words ...string) map[string]bool {
	m := make(map[string]bool, len(words))
	for _, w := range words {
		m[w] = true
	}
	return m
}

// actionWords say something is to be done with money: their presence makes
// a message one worth reading closely (and asking a model about, when the
// rules are unsure).
var actionWords = set(
	"pay", "paying", "send", "sending", "sent", "transfer", "transferring", "credit", "refund", "remit", "settle", "wire", "paid", "payment",
	"give", "dash", "drop",
	// Yoruba, Hausa, Igbo
	"san", "ranse", "fi", "tura", "biya", "aika", "zitere", "zigara", "kwuo", "kwuru", "nye",
)

// accountWords say a number is a bank account.
var accountWords = set("account", "nuban", "bank", "beneficiary", "details", "transfer", "pay", "send", "credit", "receiver", "recipient", "payee",
	"opay", "palmpay", "kuda", "moniepoint")

// refWords say a number beside them is a reference, not an account.
var refWords = set(
	"order", "orders", "reference", "ref", "tracking", "track", "txn", "transaction", "session", "invoice", "inv", "receipt", "ticket",
	"booking", "code", "token", "meter", "policy", "waybill", "id", "otp", "pin", "serial", "bvn", "nin", "tin", "rc", "plate", "imei",
	"customer", "member", "membership", "matric", "registration", "reg", "voucher", "coupon", "batch", "trx", "tx", "sku", "awb", "rrr",
	"verification", "confirmation", "case", "complaint", "parcel", "shipment", "consignment",
	// A pay-TV card, an electricity meter: their numbers are not accounts.
	"iuc", "smartcard", "card", "decoder", "dstv", "gotv", "startimes", "prepaid", "postpaid",
)

// refJoins may come between a reference word and its number: "Order no:
// 123", "tracking number is 123", "Ref #123".
var refJoins = set("number", "no", "is", "id", "na", "code", "reference", "num", "#", ":", "-", ".")

// filler words carry nothing a reading keeps: greetings, thanks, requests,
// the small words around a payment. What is left of a line once they and
// the entities are taken out may be a name.
var filler = set(
	// English
	"please", "send", "pay", "paying", "payment", "transfer", "sent", "to", "into", "in", "the", "my", "our", "your", "his", "her", "their",
	"this", "that", "these", "those", "is", "are", "was", "be", "it", "its", "me", "us", "him", "them", "you", "i", "we", "he", "she", "they",
	"a", "an", "and", "or", "with", "via", "through", "using", "at", "on", "of", "by", "from", "here", "there", "below", "above", "details",
	"account", "number", "bank", "name", "names", "thanks", "thank", "sir", "ma", "madam", "maam", "dear", "hi", "hello", "hey", "good",
	"morning", "afternoon", "evening", "night", "regards", "cheers", "urgent", "urgently", "asap", "now", "today", "tomorrow", "confirm",
	"when", "done", "ok", "okay", "yes", "no", "not", "quick", "quickly", "fast", "money", "amount", "credit", "refund", "remit", "settle",
	"own", "one", "kind", "kindly", "receive", "received", "use", "following", "as", "per", "discussed", "agreed", "balance", "total",
	"beneficiary", "receiver", "recipient", "payee", "holder", "number:", "nuban", "type", "savings", "current", "naira", "ngn",
	"wire", "mfb", "microfinance", "psb", "digital", "services", "plc", "can", "will", "would", "should", "must", "let", "know", "after",
	"before", "pls", "also", "same", "again", "just", "only", "still", "all", "for", "want", "need", "needs", "so", "if", "then", "do",
	"does", "did", "have", "has", "had", "get", "got", "make", "made", "take", "go", "come", "see", "tell", "said", "say", "check",
	"forwarded", "message", "copy", "copied", "share", "shared", "transaction", "successful", "alert", "debit", "status", "date", "time",
	"narration", "remark", "remarks", "description", "pos", "terminal", "new", "old", "other", "another", "best", "much", "more",
	"each", "every", "some", "any", "what", "which", "who", "whom", "how", "where", "why", "yet", "dont", "don't", "pending", "add",
	"list", "pay-in", "deposit", "credited", "paid", "give", "via:", "god", "bless", "welcome", "sorry", "hope", "well", "fine",
	// Pidgin
	"abeg", "oga", "na", "dey", "am", "una", "wey", "oya", "e", "o", "oo", "ooo", "sha", "abi", "jare", "jor", "biko", "wetin", "don",
	"go", "fit", "make", "give", "una", "dem", "im", "sabi", "for", "comot", "chop", "quick", "now", "sharp", "sharp-sharp", "biz",
	// Yoruba
	"joo", "jowo", "ejo", "ejoo", "e", "fi", "ranse", "si", "san", "owo", "fun", "mi", "wa", "ni", "ati", "ese", "o", "ko", "ki",
	// Hausa
	"allah", "ka", "ki", "tura", "zuwa", "kudi", "biya", "aika", "ga", "wannan", "na", "da", "don", "nagode", "sannu", "akwai",
	// Igbo
	"zitere", "zigara", "kwuo", "kwuru", "ego", "nye", "ka", "na", "daalu", "biko", "nke", "m",
)

// labels for a name, an account, a bank and an amount: a line that starts
// with one ("Account Name: Ada Obi") gives the value after it. Each is a
// list of folded, canonical words.
var (
	nameLabels = [][]string{
		{"account", "name"}, {"beneficiary", "name"}, {"account", "holder"}, {"account", "holder", "name"}, {"name", "on", "account"},
		{"name", "on", "the", "account"}, {"in", "the", "name", "of"}, {"beneficiary"}, {"receiver"}, {"receiver", "name"},
		{"recipient"}, {"recipient", "name"}, {"payee"}, {"payee", "name"}, {"name"}, {"to", "name"}, {"bank", "account", "name"},
	}
	accountLabels = [][]string{
		{"account", "number"}, {"account"}, {"beneficiary", "account"}, {"nuban"}, {"account", "no"}, {"beneficiary", "account", "number"},
		{"bank", "account"}, {"bank", "account", "number"},
	}
	bankLabels   = [][]string{{"bank"}, {"bank", "name"}, {"beneficiary", "bank"}, {"bank", "type"}}
	amountLabels = [][]string{{"amount"}, {"total"}, {"balance"}, {"price"}, {"cost"}, {"sum"}, {"fee"}, {"fees"}, {"amount", "due"},
		{"total", "due"}, {"grand", "total"}, {"amount", "to", "pay"}}
)

// titles go before a name and are not part of it as a bank writes it.
var titles = set("mr", "mrs", "miss", "ms", "dr", "engr", "chief", "alhaji", "alhaja", "hajia", "hajiya", "mallam", "malam", "pastor",
	"rev", "prof", "barr", "barrister", "madam", "mama", "baba", "iya", "aunty", "auntie", "uncle", "bro", "sis", "master", "mister",
	"hon", "dcn", "deacon", "evang", "apostle", "prince", "princess", "lady", "oba", "sen", "comrade", "comr", "elder", "mrs.",
	"mummy", "daddy", "papa", "brother", "sister")

// businessWords make a name a business's: allowed in a name, and a sign
// that words are one.
var businessWords = set("ventures", "venture", "enterprises", "enterprise", "ltd", "limited", "nig", "nigeria", "global", "stores", "store",
	"services", "foods", "food", "kitchen", "co", "company", "concept", "concepts", "international", "intl", "resources", "investments",
	"investment", "farms", "farm", "hub", "mart", "supermarket", "pharmacy", "boutique", "fashion", "fashions", "logistics", "gas",
	"oil", "motors", "autos", "electronics", "communications", "tech", "technologies", "solutions", "academy", "school", "schools",
	"church", "ministries", "foundation", "&", "and", "sons", "daughters", "brothers", "bros", "trading", "traders", "agro", "integrated",
	"properties", "homes", "plaza", "restaurant", "eatery", "bakery", "salon", "spa", "clinic", "hospital", "studio", "studios", "media")

// notNameWords are common words that are never a name: if a run of words
// holds one, it is not one.
var notNameWords = set(
	"man", "woman", "boy", "girl", "people", "person", "market", "shop", "store", "goods", "cloth", "clothes", "fabric", "food", "rice",
	"beans", "oil", "fuel", "transport", "rent", "school", "fees", "fee", "salary", "wages", "wage", "stock", "delivery", "dispatch",
	"rider", "driver", "customer", "supplier", "staff", "sister", "brother", "mother", "father", "mum", "mom", "dad", "wife", "husband",
	"friend", "son", "daughter", "cousin", "neighbour", "neighbor", "landlord", "tenant", "boss", "work", "job", "business", "office", //nolint:misspell // as people write it
	"house", "home", "car", "bike", "phone", "call", "text", "whatsapp", "sms", "email", "mail", "yesterday", "week", "month", "year",
	"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday", "price", "cost", "change", "cash", "card", "pos",
	"otp", "pin", "code", "order", "orders", "invoice", "receipt", "ref", "reference", "tracking", "number", "account", "details",
	"day", "days", "hour", "hours", "minutes", "noon", "evening", "morning", "back", "out", "up", "down", "off", "over", "under",
	"again", "first", "last", "next", "same", "item", "items", "bag", "bags", "carton", "cartons", "pieces", "piece", "unit", "units",
	"total", "balance", "pending", "failed", "successful", "reversed", "sent", "paid", "status", "approved", "confirmed", "issue",
	"problem", "sure", "true", "right", "wrong", "correct", "money", "naira", "kobo", "dollar", "dollars", "please", "thanks", "worth",
	"sold", "bought", "buy", "sell", "selling", "buying", "need", "needs", "needed", "arrive", "arrived", "land", "landed", "reach",
	"never", "ever", "always", "soon", "later", "early", "late", "both", "either", "neither", "token", "meter", "light", "nepa",
	"data", "airtime", "recharge", "bill", "bills", "electricity", "water", "waste", "levy", "tax", "vat", "fine", "deposit",
	"loan", "debt", "owe", "owes", "owing", "credit", "debit", "transfer", "payment", "refund", "pick", "drop", "deliver", "delivered",
	"invoice", "here", "there", "sharp", "abeg", "fast", "quick", "kind", "big", "small", "new", "old", "good", "bad", "best",
	"forwarded", "successful", "alert", "beneficiary", "narration", "remark", "description", "via", "terminal", "inv", "id",
	"goods", "stuff", "things", "thing", "balance", "cloth", "materials", "material", "repairs", "repair", "service", "services",
	"food", "kitchen", "foodstuff", "provisions",
	// people by what they do or are to someone
	"tailor", "mechanic", "carpenter", "plumber", "electrician", "vendor", "seller", "trader", "landlady", "aunty", "auntie", "uncle",
	"cook", "cleaner", "gateman", "security", "teacher", "doctor", "nurse", "pastor", "barber", "hairdresser", "painter", "welder",
	"bricklayer", "labourer", "laborer", "worker", "workers", "agent", "marketer", "partner", "client", "guy", "babe", "dear", "person's", //nolint:misspell // as people write it
	"belong", "belongs", "owner", "owns", "own",
)
