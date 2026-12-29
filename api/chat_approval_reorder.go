package api

// An approval of orders a workflow is about to send to suppliers on
// Taskiem (the ready-made tool that reorders what is low,
// templates/library/reorder-from-linked-suppliers.json): its subject
// carries the orders themselves under "reorders" (link.low_orders), each
// with how it is paid, beside the words every page can show. The Taskiem
// chat's card and the request on the chat apps read them from here
// (docs/spec/business-links.md, §16.13).

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// reordersField is the subject's field the orders are under.
const reordersField = "reorders"

// TaskiemApprovalReorder is the orders on an approval's card.
type TaskiemApprovalReorder struct {
	// When is how often the workflow runs, in words ("Every morning"),
	// else "".
	When   string           `json:"when,omitempty"`
	Orders []TaskiemReorder `json:"orders"`
	// Items counts the lines of every order.
	Items     int   `json:"items"`
	TotalKobo int64 `json:"total_kobo"`
	// NotListed names what is low that no supplier sells to the business.
	NotListed string `json:"not_listed,omitempty"`
}

// TaskiemReorder is one of the orders: before it is approved, how it would
// be paid; after, how it went.
type TaskiemReorder struct {
	Business  string               `json:"business"`
	Lines     []TaskiemReorderLine `json:"lines"`
	TotalKobo int64                `json:"total_kobo"`
	// Pay is later (within TermsDays, LeftKobo of the limit left before
	// it; none, no limit) or now, once the supplier accepts.
	Pay       string `json:"pay,omitempty"`
	TermsDays *int   `json:"terms_days,omitempty"`
	LeftKobo  *int64 `json:"left_kobo,omitempty"`
	// Reference and Status are the order drafted for it once approved:
	// drafted (it waits for a second person), sent or later ones.
	Reference string `json:"reference,omitempty"`
	Status    string `json:"status,omitempty"`

	link uuid.UUID
}

// TaskiemReorderLine is a line of one of the orders.
type TaskiemReorderLine struct {
	Name     string `json:"name"`
	Unit     string `json:"unit,omitempty"`
	Quantity int64  `json:"quantity"`
}

// reorderOf reads the orders of an approval's subject; nil when it is not
// one of orders to send.
func reorderOf(subject any) *TaskiemApprovalReorder {
	m, _ := subject.(map[string]any)
	if _, ok := m[reordersField].([]any); !ok {
		return nil
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return nil
	}
	var in struct {
		Reorders []struct {
			Business string `json:"business"`
			Link     string `json:"link"`
			Items    []struct {
				Name     string `json:"name"`
				Unit     string `json:"unit"`
				Quantity int64  `json:"quantity"`
			} `json:"items"`
			TotalKobo int64  `json:"total_kobo"`
			Pay       string `json:"pay"`
			TermsDays *int   `json:"terms_days"`
			LeftKobo  *int64 `json:"left_kobo"`
		} `json:"reorders"`
		NotListed string `json:"not_listed"`
	}
	if json.Unmarshal(raw, &in) != nil || len(in.Reorders) == 0 {
		return nil
	}
	out := &TaskiemApprovalReorder{Orders: []TaskiemReorder{}, NotListed: in.NotListed}
	for _, o := range in.Reorders {
		if o.Business == "" || len(o.Items) == 0 {
			return nil
		}
		x := TaskiemReorder{Business: o.Business, TotalKobo: o.TotalKobo, Pay: o.Pay, TermsDays: o.TermsDays, LeftKobo: o.LeftKobo, Lines: []TaskiemReorderLine{}}
		x.link, _ = uuid.Parse(o.Link)
		for _, l := range o.Items {
			x.Lines = append(x.Lines, TaskiemReorderLine{Name: l.Name, Unit: l.Unit, Quantity: l.Quantity})
		}
		out.Items += len(x.Lines)
		out.TotalKobo += o.TotalKobo
		out.Orders = append(out.Orders, x)
	}
	return out
}

// reorderTx is the orders of an approval as its card shows them: when the
// workflow runs, and, for a person who may see the business's purchases,
// each order as it went once approved.
func reorderTx(ctx context.Context, tx pgx.Tx, p *Principal, run uuid.UUID, subject any) (*TaskiemApprovalReorder, error) {
	out := reorderOf(subject)
	if out == nil {
		return nil, nil
	}
	var cron *string
	if err := tx.QueryRow(ctx, `SELECT (SELECT t.cron FROM triggers t WHERE t.workflow_id = r.workflow_id AND t.type = 'schedule' LIMIT 1) FROM runs r WHERE r.id = $1`, run).Scan(&cron); err != nil {
		return nil, err
	}
	if cron != nil {
		out.When = everyWords(*cron)
	}
	if !p.Can(PermStorefrontManage) {
		return out, nil
	}
	rows, err := tx.Query(ctx, `SELECT s.link_id, o.reference, o.status, COALESCE(o.pay, '') FROM purchase_orders o JOIN suppliers s ON s.tenant_id = o.tenant_id AND s.id = o.supplier_id
		WHERE o.tenant_id = $1 AND o.drafted_by = $2 AND s.link_id IS NOT NULL ORDER BY o.created_at`, p.TenantID, "workflow:"+run.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var link uuid.UUID
		var ref, status, pay string
		if err := rows.Scan(&link, &ref, &status, &pay); err != nil {
			return nil, err
		}
		for i := range out.Orders {
			if o := &out.Orders[i]; o.link == link && o.Reference == "" {
				if o.Reference, o.Status = ref, status; pay != "" {
					o.Pay = pay
				}
				break
			}
		}
	}
	return out, rows.Err()
}

// everyWords says a daily schedule by its time of day, for the head of a
// card: "Every morning"; "" for any other.
func everyWords(cron string) string {
	f := strings.Fields(cron)
	if len(f) != 5 || f[2] != "*" || f[3] != "*" || f[4] != "*" {
		return ""
	}
	h, err := strconv.Atoi(f[1])
	switch {
	case err != nil:
		return ""
	case h < 12:
		return "Every morning"
	case h < 17:
		return "Every afternoon"
	}
	return "Every evening"
}

// reorderText is the approval request on a chat app: each order with its
// items and how it is paid.
func reorderText(l lang.Tag, r *TaskiemApprovalReorder, sole bool, expires time.Time) string {
	parts := []string{tr(l, "wa.reorder.title", "total", storefront.FormatNaira(r.TotalKobo))}
	for _, o := range r.Orders {
		lines := []string{"*" + whatsapp.SafeText(o.Business) + "*, " + storefront.FormatNaira(o.TotalKobo)}
		for _, x := range o.Lines {
			n := strconv.FormatInt(x.Quantity, 10) + " " + x.Name
			if x.Unit != "" {
				n += ", " + x.Unit
			}
			lines = append(lines, whatsapp.SafeText(n))
		}
		switch o.Pay {
		case stock.PayLater:
			terms := payTerms(l, o.TermsDays)
			if o.LeftKobo != nil {
				terms = append(terms, tr(l, "wa.pay.left", "left", storefront.FormatNaira(*o.LeftKobo)))
			} else {
				terms = append(terms, tr(l, "wa.pay.no_limit"))
			}
			lines = append(lines, tr(l, "wa.reorder.later", "terms", strings.Join(terms, ", ")))
		case stock.PayNow:
			lines = append(lines, tr(l, "wa.reorder.now"))
		}
		parts = append(parts, strings.Join(lines, "\n"))
	}
	var end []string
	if r.NotListed != "" {
		end = append(end, tr(l, "wa.reorder.none", "items", whatsapp.SafeText(r.NotListed)))
	}
	if sole {
		end = append(end, tr(l, "wa.approval.sole"))
	}
	end = append(end, tr(l, "wa.reorder.expires", "time", soonWords(l, expires)))
	return strings.Join(append(parts, strings.Join(end, "\n")), "\n\n")
}

// payTerms is how many days there are to pay, as a list of none or one.
func payTerms(l lang.Tag, days *int) []string {
	switch {
	case days == nil || *days < 1:
		return nil
	case *days == 1:
		return []string{tr(l, "wa.pay.day")}
	}
	return []string{tr(l, "wa.pay.days", "days", strconv.Itoa(*days))}
}

// soonWords is a time soon to come, in Lagos: "13:24 today", "13:24
// tomorrow", else "2 Jan, 15:04".
func soonWords(l lang.Tag, t time.Time) string {
	t = t.In(storefront.Lagos)
	now := time.Now().In(storefront.Lagos)
	switch t.Format(time.DateOnly) {
	case now.Format(time.DateOnly):
		return tr(l, "time.today", "time", t.Format("15:04"))
	case now.AddDate(0, 0, 1).Format(time.DateOnly):
		return tr(l, "time.tomorrow", "time", t.Format("15:04"))
	}
	return t.Format("2 Jan, 15:04")
}
