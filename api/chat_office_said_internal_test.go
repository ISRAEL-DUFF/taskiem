package api

import "testing"

// What is said of the staff, the payroll, lists, saved things, automations,
// the account and pages (VT7), and what is none of them.
func TestReadOffice(t *testing.T) {
	for said, want := range map[string]officeSaid{
		"who is on payroll":                                  {Do: officeSay, Say: "payroll team"},
		"pay salaries for December":                          {Do: officeSay, Say: "payroll"},
		"add Kemi to payroll, 80,000 a month":                {Do: officePay, Who: "Kemi", Say: "add Kemi to payroll", Kobo: 8000000},
		"give Tunde 5,000 bonus":                             {Do: officePay, Who: "Tunde", Say: "give Tunde 5000 bonus", Kobo: 500000},
		"give Tunde a bonus of 5,000":                        {Do: officePay, Who: "Tunde", Say: "give Tunde 5000 bonus", Kobo: 500000},
		"deduct 2,000 from Tunde for lateness":               {Do: officePay, Who: "Tunde", Say: "deduct 2000 from Tunde for lateness", Kobo: 200000},
		"approve the payroll":                                {Do: officeNever, Page: "payroll"},
		"who have I paid this week":                          {Do: officeSay, Say: "payments made this week"},
		"who did we pay yesterday":                           {Do: officeSay, Say: "payments made yesterday"},
		"show me the people I pay":                           {Do: officeSay, Say: "my payees"},
		"give me a payment link for 20,000":                  {Do: officeLink, Kobo: 2000000},
		"send Bisi a payment link for 20k":                   {Do: officeLink, Who: "Bisi", Kobo: 2000000},
		"refund Bisi 3,000":                                  {Do: officeRefund, Who: "Bisi", Kobo: 300000},
		"send Bisi a message that her cake is ready":         {Do: officeMessage, Who: "Bisi", What: "Your cake is ready"},
		"text Bisi that we are closed today":                 {Do: officeMessage, Who: "Bisi", What: "We are closed today"},
		"tell all my customers we open on Saturday":          {Do: officeAll, What: "we open on Saturday"},
		"tell Tunde to sweep the shop before 8am":            {Do: officeTask, Who: "Tunde", What: "sweep the shop before 8am"},
		"give Tunde a task to count the stock tomorrow":      {Do: officeTask, Who: "Tunde", What: "count the stock tomorrow"},
		"ask the cashier to lock the till":                   {Do: officeTask, Who: "any cashier", What: "lock the till"},
		"I have finished sweeping":                           {Do: officeDone, What: "sweeping"},
		"what are my tasks":                                  {Do: officeSay, Say: "my tasks"},
		"what is waiting for my approval":                    {Do: officeSay, Say: "approvals"},
		"approve Tunde's request":                            {Do: officeSay, Say: "approvals"},
		"who is at work today":                               {Do: officeSay, Say: "who is in"},
		"I'm at work":                                        {Do: officeSay, Say: "clock in"},
		"I'm closing for today":                              {Do: officeSay, Say: "clock out"},
		"hand over my shift to Tunde":                        {Do: officeHandover, Who: "Tunde"},
		"add Kemi as cashier 08035550001":                    {Do: officeInvite, Who: "Kemi", Phone: "08035550001", Role: "cashier"},
		"add Kemi as a cashier, her number is 0803 555 0001": {Do: officeInvite, Who: "Kemi", Phone: "0803 555 0001", Role: "cashier"},
		"how do I add my staff":                              {Do: officeHow},
		"make Tunde an admin":                                {Do: officeNever, Page: "staff"},
		"show my lists":                                      {Do: officeSay, Say: "all my lists"},
		"make a list of my wholesale customers":              {Do: officeListNew, What: "wholesale customers"},
		"add Bisi to my wholesale customers":                 {Do: officeListAdd, Who: "Bisi", What: "wholesale customers"},
		"what is Bisi's address":                             {Do: officeDetail, Who: "Bisi", Field: "address"},
		"find Bisi's phone number":                           {Do: officeDetail, Who: "Bisi", Field: "phone number"},
		"what is my account number":                          {Do: officeDetail, Field: "account number"},
		"save my account number 0123456789 GTBank":           {Do: officeSave, Who: "my", Field: "account number", What: "0123456789 GTBank"},
		"save this address, 12 Admiralty Way Lekki":          {Do: officeSave, Field: "address", What: "12 Admiralty Way Lekki"},
		"share my account number with Bisi":                  {Do: officeShare, Field: "account number", Who: "Bisi"},
		"send Bisi my account number":                        {Do: officeShare, Field: "account number", Who: "Bisi"},
		"when does my CAC expire":                            {Do: officeExpires, What: "CAC"},
		"remind me to call Bisi tomorrow at 10":              {Do: officeRemind, What: "to call Bisi tomorrow at 10"},
		"can you remind me to call Bisi tomorrow?":           {Do: officeRemind, What: "to call Bisi tomorrow"},
		"stop reminding me to check stock":                   {Do: officeStop, What: "check stock"},
		"what are my reminders":                              {Do: officeSay, Say: "my reminders"},
		"run the salary reminder":                            {Do: officeRun, What: "salary reminder"},
		"start the salary reminders automation":              {Do: officeRun, What: "salary reminders"},
		"stop the salary reminders":                          {Do: officeEnd, What: "salary reminders"},
		"every Friday remind people who owe me":              {Do: officeBuild, What: "every Friday remind people who owe me"},
		"send me a sales report every evening":               {Do: officeBuild, What: "send me a sales report every evening"},
		"switch to my other business":                        {Do: officeSwitch},
		"change language to Pidgin":                          {Do: officeLang, What: "pidgin"},
		"upgrade my plan":                                    {Do: officeSay, Say: "plan"},
		"sign me in on my laptop":                            {Do: officeSignIn},
		"how many voice minutes do I have left":              {Do: officeSay, Say: "voice minutes"},
		"what can you do":                                    {Do: officeCan},
		"I need help, I want to talk to a person":            {Do: officeHuman},
		"change my password":                                 {Do: officeNever, Page: "account"},
		"change our bank account to 0123456789 GTBank":       {Do: officeNever, Page: "banks"},
		"open payroll":                                       {Do: officePage, Page: "payroll"},
		"take me to settings":                                {Do: officePage, Page: "settings"},
		"go to the staff page":                               {Do: officePage, Page: "staff"},
	} {
		got, ok := readOffice(said)
		got.Sure, got.Kind, got.Action = false, "", ""
		if !ok || got != want {
			t.Errorf("%q: %+v (%v), want %+v", said, got, ok, want)
		}
	}
	for _, said := range []string{
		"sold 2 bags of rice for 90,000 cash", "Bisi owes me 5,000", "tell me what I sold today", "add 15 bags of rice", "add 2 rice to the cart",
		"show me my orders", "open orders", "open the shop", "give Tunde 5,000", "I paid Tunde 5,000", "remind me when @car insurance is due",
		"good morning", "run out of rice", "how much did Tunde sell today", "when is Bisi's booking", "tell me that again",
		"when does my order arrive?", "remind Bisi to pay me?",
	} {
		if got, ok := readOffice(said); ok && got.Sure {
			t.Errorf("%q taken for %+v", said, got)
		}
	}
	for s, want := range map[string]bool{"sweep the shop": true, "Sweeping the floor": true, "count the stock": false} {
		if taskLike("sweeping", s) != want {
			t.Errorf("sweeping, of %q: not %v", s, want)
		}
	}
	for _, x := range []struct {
		said, name string
		is         bool
	}{{"salary reminder", "Salary reminders", true}, {"salary", "Salary reminders", true}, {"music", "Salary reminders", false}, {"the", "Salary reminders", false}} {
		if is, _ := autoLike(x.said, x.name); is != x.is {
			t.Errorf("%q, of %q: not %v", x.said, x.name, x.is)
		}
	}
	if s := voicePretty("remind me 2026-12-25 10:00: pay 5000"); s != "remind me 2026-12-25 10:00: pay ₦5,000" {
		t.Errorf("a date for money: %q", s)
	}
}

// Every page opened by name has a path of this app, and no two are called
// the same.
func TestOfficePages(t *testing.T) {
	names := map[string]string{}
	for _, p := range officePages {
		if p.path == "" || p.path[0] != '/' || p.title == "" || p.may == nil {
			t.Errorf("%s: %+v", p.key, p)
		}
		for _, n := range p.names {
			if of := names[n]; of != "" {
				t.Errorf("%q is both %s and %s", n, of, p.key)
			}
			if names[n] = p.key; matchKey(n) != n {
				t.Errorf("%q is never said so: %q", n, matchKey(n))
			}
		}
	}
	for _, sh := range officeShapes {
		if n, ok := sh.to(make([]string, 12)); ok && n.Page != "" && pageByKey(n.Page).key != n.Page {
			t.Errorf("no page %q", n.Page)
		}
	}
}
