package api

import "regexp"

// What voice can do, as the model is told it (voice_ai.go): what each is, in
// a line, the values it takes, and Taskiem's own command of it, which
// voice's readers read with no model (TestVoiceActsAreRead says each to a
// business). A new thing voice can do belongs here too.

func vText(key, what, eg string) voiceActValue {
	return voiceActValue{key: key, kind: "text", what: what, eg: eg}
}
func vWho(what, eg string) voiceActValue {
	return voiceActValue{key: "who", kind: "who", what: what, eg: eg}
}
func vMoney(key, what, eg string) voiceActValue {
	return voiceActValue{key: key, kind: "money", what: what, eg: eg}
}
func vOne(key, eg string, choices ...string) voiceActValue {
	return voiceActValue{key: key, kind: "choice", choices: choices, eg: eg}
}

var (
	vHow    = vOne("how", "cash", "cash", "transfer")
	vPaid   = vOne("paid", "cash", "cash", "transfer", "pos")
	vPupil  = vWho("the student or the parent, by name", "Tolu Okafor")
	vClass  = vText("class", "the class", "JSS 2 B")
	vPhone  = vText("phone", "phone number", "08031110099")
	vPeriod = vOne("period", "today", "today", "yesterday", "this week", "this month")
)

// voiceActNotSchool are what a school does not do: its money comes in as
// fees.
var voiceActNotSchool = map[string]bool{"sell": true, "sell_credit": true, "sales": true, "owe_paid": true, "owe_cleared": true, "owe_all_remind": true, "owe_remind": true}

var voiceActs = []voiceAct{
	// Sales.
	{id: "sell", does: "sales.sell", what: "a sale just made, paid for", say: "sold {what}[ for {amount}][ {paid}]",
		vals: []voiceActValue{vText("what", "the goods or the service, with how many", "2 bags of rice"), vMoney("amount", "total paid", "90,000"), vPaid}},
	{id: "sell_credit", does: "sales.sell", what: "goods a named person took and will pay for later", say: "sold {what}[ for {amount}] on credit to {who}",
		vals: []voiceActValue{vText("what", "the goods, with how many", "1 bag of rice"), vMoney("amount", "price", "45,000"), vWho("who took them", "Bisi")},
		only: regexp.MustCompile(`(?i)\b(?:credit|ow(?:e|es|ing)|pay|balance|debt|later)\b`)},
	{id: "sales", does: "sales.today", what: "ask how sales or business went", say: "how did we do {period}", vals: []voiceActValue{vPeriod}},
	{id: "handover", does: "sales.handover", what: "hand over the shift or the till to someone", say: "hand over my shift to {who}", vals: []voiceActValue{vWho("who takes over", "Tunde")}},

	// Stock.
	{id: "stock_in", does: "stock.add", what: "goods that came in to the shop", say: "add {what}", vals: []voiceActValue{vText("what", "how many, and of what", "10 bags of rice")}},
	{id: "stock_spoilt", does: "stock.adjust", what: "goods spoilt, damaged or expired", say: "{what} spoilt", vals: []voiceActValue{vText("what", "how many, and of what", "2 bags of rice")}},
	{id: "stock_missing", does: "stock.adjust", what: "goods stolen or missing", say: "{what} missing", vals: []voiceActValue{vText("what", "how many, and of what", "1 carton of indomie")}},
	{id: "stock_left", does: "stock.count", what: "say how many of a thing are left, as counted", say: "we have {what} left", vals: []voiceActValue{vText("what", "how many, and of what", "18 bags of rice")}},
	{id: "stock_finished", does: "stock.count", what: "say a thing is finished, none left", say: "{what} is finished", vals: []voiceActValue{vText("what", "the thing", "garri")}},
	{id: "stock_low", does: "stock.low", what: "ask what is running low", say: "what is running low"},
	{id: "stock_one", does: "stock.one", what: "ask how many of a thing are left", say: "how many {what} do we have", vals: []voiceActValue{vText("what", "the thing", "rice")}},

	// Products and the shop's page.
	{id: "price", does: "products.price", what: "change what a thing sells for", say: "change the price of {what} to {amount}",
		vals: []voiceActValue{vText("what", "the thing", "rice"), vMoney("amount", "new price", "48,000")}},
	{id: "product_new", does: "products.add", what: "put a new thing on sale", say: "add {what} to my shop[ at {amount}]",
		vals: []voiceActValue{vText("what", "the thing", "meat pie"), vMoney("amount", "price", "1,500")}},
	{id: "hide", does: "products.hide", what: "take a thing off the shop's page", say: "hide {what}", vals: []voiceActValue{vText("what", "the thing", "indomie")}},
	{id: "show", does: "products.hide", what: "put a thing back on the shop's page", say: "show {what} again", vals: []voiceActValue{vText("what", "the thing", "indomie")}},
	{id: "hours", does: "page.hours", what: "change the hours they open", say: "we open {when}", vals: []voiceActValue{vText("when", "the hours and days", "8 to 6 on weekdays")}},
	{id: "shop_close", does: "page.shut", what: "stop taking orders for now", say: "close the shop"},
	{id: "shop_open", does: "page.shut", what: "take orders again", say: "open the shop"},

	// Orders, riders and bookings.
	{id: "orders", does: "orders.open", what: "ask which orders are waiting", say: "what orders do I have"},
	{id: "order_ready", does: "orders.move", what: "say a customer's order is ready", say: "{who}'s order is ready", vals: []voiceActValue{vWho("the customer", "Bisi")}},
	{id: "order_delivered", does: "orders.move", what: "say a customer's online order was delivered", say: "{who}'s order has been delivered", vals: []voiceActValue{vWho("the customer", "Bisi")}},
	{id: "order_cancel", does: "orders.move", what: "cancel a customer's order", say: "cancel {who}'s order", vals: []voiceActValue{vWho("the customer", "Bisi")},
		only: regexp.MustCompile(`(?i)\b(?:cancel|comot|remove|stop|no\s+(?:longer|more)|changed\s+(?:her|his|their)\s+mind)\b`)},
	{id: "order_paid", does: "orders.paid", what: "say a customer paid for their online order", say: "{who} has paid for the order", vals: []voiceActValue{vWho("the customer", "Bisi")}},
	{id: "order_refund", does: "orders.refund", what: "give a customer back the money of their online order", say: "refund {who}'s order", vals: []voiceActValue{vWho("the customer", "Bisi")}},
	{id: "order_rider", does: "riders.give", what: "give a customer's order to a rider", say: "give {who}'s order to {rider}",
		vals: []voiceActValue{vWho("the customer", "Bisi"), {key: "rider", kind: "who", what: "the rider", eg: "Musa"}}},
	{id: "order_back", does: "riders.back", what: "take a customer's order back from the rider who has it", say: "take {who}'s order back from {rider}",
		vals: []voiceActValue{vWho("the customer", "Bisi"), {key: "rider", kind: "who", what: "the rider", eg: "Musa"}}},
	{id: "deliveries", does: "riders.today", what: "ask which deliveries are out today", say: "what deliveries are out today"},
	{id: "riders_free", does: "riders.list", what: "ask which rider is free", say: "who is free to deliver"},
	{id: "bookings", does: "bookings.today", what: "ask who is booked", say: "what bookings do I have today"},
	{id: "booking_move", does: "bookings.move", what: "move a customer's booking", say: "move {who}'s booking to {when}", vals: []voiceActValue{vWho("the customer", "Bisi"), vText("when", "the new time", "3pm")}},
	{id: "booking_cancel", does: "bookings.cancel", what: "cancel a customer's booking", say: "cancel {who}'s booking", vals: []voiceActValue{vWho("the customer", "Bisi")}},
	{id: "day_off", does: "bookings.off", what: "take no bookings on a day", say: "I'm not working on {when}", vals: []voiceActValue{vText("when", "the day", "Saturday")}},

	// Suppliers.
	{id: "suppliers", does: "buying.list", what: "ask who they buy from", say: "who are my suppliers"},
	{id: "order_from", does: "buying.order", what: "order goods from a supplier", say: "order {what} from {who}", vals: []voiceActValue{vText("what", "how many, and of what", "20 bags of rice"), vWho("the supplier", "Dangote")}},
	{id: "supplier_new", does: "buying.add", what: "keep a new supplier", say: "add {who} as a supplier {phone}", vals: []voiceActValue{vWho("the supplier", "Dangote"), vPhone}},

	// Money.
	{id: "supplier_owed", does: "buying.bills", what: "ask what the business owes a supplier", say: "what do I owe {who}", vals: []voiceActValue{vWho("the supplier", "Dangote")}},
	{id: "spent", does: "money.spent", what: "money the business spent, already paid", say: "spent[ {amount}] on {what}",
		vals: []voiceActValue{vMoney("amount", "how much", "5,000"), vText("what", "what it was spent on", "fuel")}},
	{id: "cash_in", does: "money.cash", what: "the owner's own money put in the till", say: "cash in {amount}[ {what}]",
		vals: []voiceActValue{vMoney("amount", "how much", "20,000"), vText("what", "what for", "change")}},
	{id: "cash_out", does: "money.cash", what: "money the owner took from the till for themselves", say: "I took {amount} from the till[ for {what}]",
		vals: []voiceActValue{vMoney("amount", "how much", "10,000"), vText("what", "what for", "food")}},
	{id: "invoice", does: "money.invoice", what: "make a customer an invoice or a bill", say: "make an invoice for {who}[ for {amount}][ for {what}]",
		vals: []voiceActValue{vWho("the customer", "Bisi"), vMoney("amount", "total", "20,000"), vText("what", "what it is for", "catering")}},
	{id: "invoices", does: "money.invoices", what: "ask which invoices are not paid", say: "how many invoice never pay"},
	{id: "balance", does: "pay.list", what: "ask what is in their Taskiem account", say: "what's my balance"},
	{id: "paid_who", does: "pay.list", what: "ask who the business paid", say: "who have we paid this week"},

	// Money out: each stops at the PIN.
	{id: "pay", does: "pay.person", what: "send money now to someone", say: "pay {who}[ {amount}]", vals: []voiceActValue{vWho("who to", "Bisi"), vMoney("amount", "how much", "5,000")},
		only: regexp.MustCompile(`(?i)\b(?:pay|send|transfer|give|settle|dash|wire)\b`)},
	{id: "payroll", does: "pay.payroll", what: "pay the staff's salaries, or see payroll", say: "payroll"},
	{id: "payroll_add", does: "pay.payroll", what: "put a member of staff on the salary list", say: "put {who} on payroll", vals: []voiceActValue{vWho("the staff member", "Kemi")}},
	{id: "airtime", what: "buy airtime for a phone number", say: "buy {amount} naira airtime for {phone}", vals: []voiceActValue{vMoney("amount", "how much", "500"), vPhone}},
	{id: "airtime_me", what: "buy airtime for their own phone", say: "recharge my phone with {amount}", vals: []voiceActValue{vMoney("amount", "how much", "1,000")}},
	{id: "light", what: "buy electricity or pay the light bill", say: "pay my NEPA bill"},
	{id: "tv", what: "renew DStv, GOtv or StarTimes", say: "renew my DStv", only: regexp.MustCompile(`(?i)\bdstv\b`)},

	// Who owes.
	{id: "owe", does: "owe.add", what: "money a named customer owes the business", say: "{who} owes me[ {amount}][ for {what}]",
		vals: []voiceActValue{vWho("the customer", "Bisi"), vMoney("amount", "how much", "5,000"), vText("what", "what for", "rice")}},
	{id: "owe_paid", does: "owe.paid", what: "a customer paid what they owed, or part of it", say: "{who} paid {amount}[ {how}]",
		vals: []voiceActValue{vWho("the customer", "Bisi"), vMoney("amount", "how much", "1,000"), vHow}},
	{id: "owe_cleared", does: "owe.paid", what: "a customer paid everything they owed", say: "{who} has paid everything[ {how}]", vals: []voiceActValue{vWho("the customer", "Bisi"), vHow}},
	{id: "owe_list", does: "owe.list", what: "ask who owes the business", say: "who owes me money"},
	{id: "owe_one", does: "owe.list", what: "ask what one customer owes", say: "how much is {who} owing me", vals: []voiceActValue{vWho("the customer", "Bisi")}},
	{id: "owe_remind", does: "owe.send", what: "remind one customer of what they owe", say: "remind {who} to pay me", vals: []voiceActValue{vWho("the customer", "Bisi")}},
	{id: "owe_all_remind", does: "owe.send", what: "remind everyone who owes, once, now", say: "remind everybody that is owing me"},
	{id: "message", does: "owe.send", what: "send one customer a message", say: "send {who} a message that {what}",
		vals: []voiceActValue{vWho("the customer", "Bisi"), vText("what", "what to tell them", "the cake is ready")}},
	{id: "account_send", does: "saved.share", what: "send a customer the business's own account number", say: "share my account number with {who}", vals: []voiceActValue{vWho("the customer", "Bisi")}},

	// Staff.
	{id: "my_tasks", does: "staff.mine", what: "ask what work is on the speaker", say: "my tasks"},
	{id: "task_done", does: "staff.mine", what: "the speaker finished work they were given", say: "that {what}, I don do am finish", vals: []voiceActValue{vText("what", "the work", "sweeping")}},
	{id: "task", does: "staff.give", what: "give a member of staff something to do", say: "tell {who} to {what}[ {when}]",
		vals: []voiceActValue{vWho("the member of staff", "Tunde"), vText("what", "the work, starting with what to do", "sweep the shop"), vText("when", "by when, as said", "before 8am")}},
	{id: "approvals", does: "staff.approvals", what: "ask what waits for their approval", say: "what is waiting for my approval"},
	{id: "clock_in", what: "the speaker is at work", say: "clock in"},
	{id: "clock_out", what: "the speaker is leaving work", say: "clock out"},
	{id: "who_in", what: "ask who is at work", say: "who is at work"},

	// Lists and saved things.
	{id: "lists", does: "lists.all", what: "ask what lists they keep", say: "show my lists"},
	{id: "list_add", does: "lists.add", what: "put someone or something in a list they keep", say: "add {what} to {list}",
		vals: []voiceActValue{vText("what", "who or what goes in", "Bisi"), vText("list", "the list", "wholesale customers")}},
	{id: "list_new", does: "lists.new", what: "start a new list", say: "make a new list of {what}", vals: []voiceActValue{vText("what", "what goes in it", "Christmas buyers")}},
	{id: "keep", does: "saved.add", what: "keep someone's address or phone number for later", say: "save {who}'s {field}, {what}",
		vals: []voiceActValue{vWho("whose", "Musa"), vOne("field", "address", "address", "phone number"), vText("what", "the address or number", "12 Allen Avenue")}},
	{id: "detail", does: "saved.ask", what: "ask a detail kept of someone: phone, address, account number", say: "what is {who}'s {field}",
		vals: []voiceActValue{vWho("whose", "Musa"), vOne("field", "phone number", "phone number", "address", "account number")}},
	{id: "expires", does: "saved.ask", what: "ask when a paper or a licence expires", say: "when does our {what} expire", vals: []voiceActValue{vText("what", "the paper", "food permit")}},
	{id: "remind_me", does: "saved.add", what: "remind the speaker of something, at a time or often", say: "remind me to {what}[ {when}]",
		vals: []voiceActValue{vText("what", "what to do, starting with the doing word", "go to the bank"), vText("when", "when, or how often, as said", "tomorrow at 8am")}},
	{id: "reminders", does: "saved.reminders", what: "ask what they are to be reminded of", say: "what are my reminders"},
	{id: "remind_stop", does: "saved.reminders", what: "stop a reminder of theirs", say: "stop reminding me about {what}", vals: []voiceActValue{vText("what", "what it is about", "the rent")}},

	// Automations.
	{id: "auto_status", does: "auto.status", what: "ask what ran by itself, and whether it failed", say: "what ran today"},
	{id: "auto_stop", does: "auto.status", what: "stop something that runs by itself", say: "stop {what} automation", vals: []voiceActValue{vText("what", "its name", "salary reminders")}},
	{id: "auto_run", does: "auto.run", what: "run once, now, something that is already set up", say: "run {what}", vals: []voiceActValue{vText("what", "its name", "Salary reminders")}},
	{id: "auto_new", does: "auto.build", what: "have something done by itself from now on, at times or when something happens", say: "build {what}",
		vals: []voiceActValue{vText("what", "all of what it should do and when, as said", "send me a sales report every evening")}},

	// The school.
	{id: "fees_paid", does: "school.pay", what: "school fees paid for a student", say: "{who} paid {amount} for school fees[ {paid}]",
		vals: []voiceActValue{vPupil, vMoney("amount", "how much", "50,000"), vPaid}},
	{id: "fees_owed", does: "school.balance", what: "ask what a student owes", say: "how much is {who} owing", vals: []voiceActValue{vPupil}},
	{id: "fees_class", does: "school.debtors", what: "ask who in a class has not paid", say: "debtors in {class}", vals: []voiceActValue{vClass}},
	{id: "fees_debtors", does: "school.debtors", what: "ask which students have not paid", say: "who hasn't paid school fees"},
	{id: "fees_today", does: "school.today", what: "ask what fees came in today", say: "how much fees did we collect today"},
	{id: "fees_remind", does: "school.remind", what: "remind a student's parents of their fees", say: "remind {who}'s parents about the fees", vals: []voiceActValue{vPupil}},
	{id: "fees_remind_class", does: "school.remind", what: "remind the parents in a class of their fees", say: "remind {class} parents about the fees", vals: []voiceActValue{vClass}},
	{id: "fees_remind_all", does: "school.remind", what: "remind every parent who owes", say: "remind parents that owe fees"},
	{id: "cleared", does: "school.clear", what: "ask whether a student may sit exams", say: "is {who} cleared for exams", vals: []voiceActValue{vPupil}},
	{id: "cleared_class", does: "school.clear", what: "ask who in a class may sit exams", say: "who is cleared for exams in {class}", vals: []voiceActValue{vClass}},
	{id: "students", does: "school.students", what: "ask who is in a class", say: "show me students in {class}", vals: []voiceActValue{vClass}},

	// The account.
	{id: "plan", does: "account.plan", what: "ask about, renew or change their Taskiem plan", say: "what plan am I on"},
	{id: "language", does: "account.lang", what: "have Taskiem speak another language", say: "change language to {what}",
		vals: []voiceActValue{vOne("what", "Pidgin", "Pidgin", "English", "Yoruba", "Hausa", "Igbo")}},
	{id: "page", what: "open one of the app's pages", say: "open the {what} page", vals: []voiceActValue{{key: "what", kind: "page", what: "the page's name", eg: "staff"}}},
	{id: "person", does: "account.person", what: "talk to a person at Taskiem, for help", say: "I want to talk to a person"},
	{id: "help", what: "ask what Taskiem can do", say: "what can you do"},
}
