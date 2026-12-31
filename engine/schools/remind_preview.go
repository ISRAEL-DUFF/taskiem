package schools

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// What a reminder will say before it is sent, for the chat's read-back
// ("remind the Okafors", docs/spec/voice.md §29): the students chosen,
// by family, each family's next rung and its message as SendReminders
// would word it now, and those who would be skipped, with why. The
// skipping rules are SendReminders' own (remind, skipWhy).

// ReminderLink stands in a preview where each family's own fees page link
// goes once the message is sent.
const ReminderLink = "(their fees page link)"

// FamilyReminder is one family's reminder as it would go now.
type FamilyReminder struct {
	FamilyID uuid.UUID `json:"family_id"`
	Rung     int       `json:"rung"`
	Students []Debtor  `json:"students"`
	// Guardians are who it goes to, by name; Reached, each with the way
	// it would go (whatsapp, telegram or sms), those with a phone.
	Guardians   []string        `json:"guardians"`
	Reached     []GuardianReach `json:"reached"`
	BalanceKobo int64           `json:"balance_kobo"`
	Text        string          `json:"text"`
}

// GuardianReach is a guardian a reminder would reach, and how: on the
// chat app they tapped in on, else by SMS (SendFamily's choice).
type GuardianReach struct {
	Name string `json:"name"`
	Via  string `json:"via"`
}

// ReminderSkip is a student chosen who would not be reminded now.
type ReminderSkip struct {
	Debtor Debtor `json:"debtor"`
	Reason string `json:"reason"`
}

// ReminderPlan is what a send to the students chosen would do now.
type ReminderPlan struct {
	Families []FamilyReminder `json:"families"`
	Skipped  []ReminderSkip   `json:"skipped"`
}

// Students is every student the plan reminds.
func (p ReminderPlan) Students() []uuid.UUID {
	var out []uuid.UUID
	for _, f := range p.Families {
		for _, d := range f.Students {
			out = append(out, d.StudentID)
		}
	}
	return out
}

// NextRung is the rung after the last one a debtor's family got: the
// first when none was sent, and never past the one for the days they are
// late (RungForDays), however many were sent: a family is not written to
// more firmly than its due date says.
func NextRung(d Debtor) int {
	if d.LastReminder == nil || d.LastReminder.Nobody {
		return 1
	}
	return min(d.LastReminder.Rung+1, RungForDays(daysLate(d)))
}

// OwingDebtors are the school's debtors among the students given, in the
// Debtors page's order (every student with a balance on a sent invoice).
func (s *Schools) OwingDebtors(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, students []uuid.UUID) ([]Debtor, error) {
	if err := need(ctx, tx, tenant); err != nil {
		return nil, err
	}
	all, err := s.allDebtors(ctx, tx, tenant)
	if err != nil {
		return nil, err
	}
	want := map[uuid.UUID]bool{}
	for _, id := range students {
		want[id] = true
	}
	var out []Debtor
	for _, d := range all {
		if want[d.StudentID] {
			out = append(out, d)
		}
	}
	return out, nil
}

// PlanReminders is what reminding these debtors would do now: by family,
// each family at the rung given, else at the next rung of the child
// furthest up the ladder (so a family gets one message), worded as the
// school's ladder words it.
func (s *Schools) PlanReminders(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, debtors []Debtor, rung ...int) (ReminderPlan, error) {
	out := ReminderPlan{Families: []FamilyReminder{}, Skipped: []ReminderSkip{}}
	today := s.today()
	byFamily := map[uuid.UUID]*FamilyReminder{}
	var order []uuid.UUID
	for _, d := range debtors {
		why := ""
		switch {
		case d.FamilyID == nil:
			why = "no family to send to: add a guardian on Families"
		case d.Promise != nil && d.Promise.Status == PromiseOpen && daysPast(today, d.Promise.PromisedOn) == 0:
			why = "a promise to pay by " + dateWords(d.Promise.PromisedOn)
		case d.Plan != nil && d.Plan.State == PlanGood:
			why = "a payment plan in good standing"
		case d.BalanceKobo <= 0:
			why = "nothing due"
		}
		if why != "" {
			out.Skipped = append(out.Skipped, ReminderSkip{Debtor: d, Reason: why})
			continue
		}
		f, ok := byFamily[*d.FamilyID]
		if !ok {
			f = &FamilyReminder{FamilyID: *d.FamilyID}
			byFamily[*d.FamilyID] = f
			order = append(order, *d.FamilyID)
		}
		f.Students = append(f.Students, d)
		f.BalanceKobo += d.BalanceKobo
		f.Rung = max(f.Rung, NextRung(d))
		if len(rung) > 0 {
			f.Rung = rung[0]
		}
	}
	if len(order) == 0 {
		return out, nil
	}
	wording, err := ReminderWording(ctx, tx, tenant)
	if err != nil {
		return out, err
	}
	issuing, err := GetIssuing(ctx, tx, tenant)
	if err != nil {
		return out, err
	}
	for _, id := range order {
		f := byFamily[id]
		// One message per rung per day about a child, as SendReminders keeps.
		already, err := remindedToday(ctx, tx, tenant, id, f.Rung, today)
		if err != nil {
			return out, err
		}
		left := f.Students[:0:0]
		for _, d := range f.Students {
			if already[d.StudentID] {
				f.BalanceKobo -= d.BalanceKobo
				out.Skipped = append(out.Skipped, ReminderSkip{Debtor: d, Reason: fmt.Sprintf("the family was sent reminder %d today already", f.Rung)})
				continue
			}
			left = append(left, d)
		}
		if f.Students = left; len(left) == 0 {
			continue
		}
		picks := make([]*chosen, len(f.Students))
		for i := range f.Students {
			picks[i] = &chosen{d: f.Students[i], rung: f.Rung}
		}
		v, err := s.reminderVars(ctx, tx, tenant, picks, issuing.Channel)
		if err != nil {
			return out, err
		}
		v.Link = ReminderLink
		f.Text = RenderReminder(wording[f.Rung], v)
		fam, err := s.families(ctx, tx, tenant, &id)
		if err != nil {
			return out, err
		}
		for _, fm := range fam {
			for _, g := range fm.Guardians {
				n := strings.TrimSpace(g.Name)
				if n == "" || n == Erased {
					continue
				}
				f.Guardians = append(f.Guardians, n)
				if g.Phone == "" {
					continue
				}
				via, err := s.guardianVia(ctx, tx, tenant, g.Phone)
				if err != nil {
					return out, err
				}
				if via != "" {
					f.Reached = append(f.Reached, GuardianReach{Name: n, Via: via})
				}
			}
		}
		out.Families = append(out.Families, *f)
	}
	return out, nil
}

// guardianVia is how a message to a guardian's phone would go, as
// sendGuardian chooses, without sending: the chat app they tapped in on,
// else SMS; "" when nothing would go.
func (s *Schools) guardianVia(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, phone string) (string, error) {
	if s.Invoices != nil && s.Invoices.Reach.Ready() && len(s.Invoices.Chat) > 0 {
		t, ok, err := s.Invoices.Reach.FindTx(ctx, tx, tenant, uuid.Nil, phone, s.Invoices.Chat)
		if err != nil {
			return "", err
		}
		if ok && t.Contact != uuid.Nil {
			return t.Channel, nil
		}
	}
	if s.Invoices == nil || s.Invoices.Messages == nil {
		return "", nil
	}
	return "sms", nil
}
