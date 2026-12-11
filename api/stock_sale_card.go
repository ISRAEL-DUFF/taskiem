package api

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/pdf"
	"github.com/israel-duff/taskiem/engine/stock"
)

// The Sale card (the chat's selling cards, decided with the founder on
// 10 December 2026): a sale recorded from the Taskiem chat's Sell sheet
// stays in the chat as a card (chat_history kind "sale") with what was
// sold, how it was paid and what is left of each item; "See the sale"
// reads it again (GET /v1/stock/sales/{id}); "Send receipt" shares a
// signed link to the sale's receipt, a plain page and its PDF, from the
// phone's share menu. No number is asked for or kept.

// saleLeftItem is what is left of an item a sale sold, once sold.
type saleLeftItem struct {
	Name    string `json:"name"`
	Unit    string `json:"unit"`
	Left    int64  `json:"left"`
	Reorder *int64 `json:"reorder_level"`
}

// saleCardLine is a line of the card.
type saleCardLine struct {
	Name      string `json:"name"`
	Quantity  int64  `json:"quantity"`
	Unit      string `json:"unit"`
	PriceKobo int64  `json:"price_kobo"`
	LineKobo  int64  `json:"line_kobo"`
}

// saleCardMsg is a sale card's text.
type saleCardMsg struct {
	SaleID     uuid.UUID      `json:"sale_id"`
	Reference  string         `json:"reference"`
	AmountKobo int64          `json:"amount_kobo"`
	PaidHow    string         `json:"paid_how"`
	Lines      []saleCardLine `json:"lines"`
	Left       []saleLeftItem `json:"left"`
}

// saleLeft is what is left of each item lines sold, read after the sale:
// only items that keep stock, each once, in the sale's order. Empty when
// the catalogue cannot be read now (the sale was recorded either way).
func (s *Server) saleLeft(ctx context.Context, tenant uuid.UUID, lines []stock.SaleLine) []saleLeftItem {
	out := []saleLeftItem{}
	_, items, err := s.stockItems(ctx, tenant)
	if err != nil {
		return out
	}
	byID := make(map[string]stock.Item, len(items))
	for _, it := range items {
		byID[it.ID] = it
	}
	seen := map[string]bool{}
	for _, l := range lines {
		it, ok := byID[l.ItemID]
		if !ok || it.Stock == nil || seen[l.ItemID] {
			continue
		}
		seen[l.ItemID] = true
		out = append(out, saleLeftItem{Name: it.Name, Unit: it.Unit, Left: *it.Stock, Reorder: it.Reorder})
	}
	return out
}

// saleCard keeps a sale recorded from the Taskiem chat as its card there,
// for the person who sold it, when the business has chat tools on; their
// chat apps are told it as its diary line.
func (s *Server) saleCard(ctx context.Context, p *Principal, x stock.CounterSale, left []saleLeftItem) {
	if p == nil || p.UserID == uuid.Nil || p.TenantID == uuid.Nil {
		return
	}
	var on bool
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) (err error) {
		on, err = chatToolsOn(ctx, tx, p.TenantID)
		return err
	}); err != nil || !on {
		return
	}
	m := saleCardMsg{SaleID: x.ID, Reference: x.Reference, AmountKobo: x.AmountKobo, PaidHow: x.PaidHow, Lines: make([]saleCardLine, 0, len(x.Lines)), Left: left}
	for _, l := range x.Lines {
		m.Lines = append(m.Lines, saleCardLine{Name: l.Item, Quantity: l.Quantity, Unit: l.Unit, PriceKobo: l.PriceKobo, LineKobo: l.LineKobo})
	}
	b, _ := json.Marshal(m)
	s.keepHistory(ctx, p.TenantID, p.UserID, "web", false, "sale", string(b), nil)
	t := strings.Join(strings.Fields(saleWords(x.Lines, x.AmountKobo, x.PaidHow)), " ")
	if len([]rune(t)) > 300 {
		t = string([]rune(t)[:299]) + "…"
	}
	s.queueDiaryTell(p.TenantID, p.UserID, t)
}

// getSale is GET /v1/stock/sales/{id}: one sale, as the day's list has
// it, with the link to its receipt ("" for a sale undone, or without a
// public address) and the business's name to send it under.
func (s *Server) getSale(w http.ResponseWriter, r *http.Request) {
	if !s.Stock.Ready() {
		writeErr(w, http.StatusServiceUnavailable, "stock is not available on this platform")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "no such sale")
		return
	}
	p := principalFrom(r.Context())
	x, err := s.Stock.GetSale(r.Context(), p.TenantID, id)
	if errors.Is(err, pgx.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "no such sale")
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var business string
	if err := s.tx(r, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `SELECT name FROM tenants WHERE id = $1`, p.TenantID).Scan(&business)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	url := ""
	if x.UndoneAt == nil {
		url = s.saleReceiptURL(p.TenantID, x.ID)
	}
	writeJSON(w, http.StatusOK, map[string]any{"sale": x, "business": business, "receipt_url": url})
}

// --- the receipt, by its signed link ---

// saleReceiptDays is how long a sale's receipt link works after the sale.
const saleReceiptDays = 90

// saleReceiptToken is the link's token for a sale's receipt: the business
// and the sale, signed; "" without a key to sign with.
func (s *Server) saleReceiptToken(tenant, id uuid.UUID) string {
	key := s.chatSigner().Key
	if len(key) < 32 {
		return ""
	}
	body := append(tenant[:], id[:]...)
	m := hmac.New(sha256.New, key)
	m.Write([]byte("sale-receipt:"))
	m.Write(body)
	return base64.RawURLEncoding.EncodeToString(body) + "." + base64.RawURLEncoding.EncodeToString(m.Sum(nil)[:16])
}

// saleReceiptURL is the link to a sale's receipt page; "" without a
// public address or a key.
func (s *Server) saleReceiptURL(tenant, id uuid.UUID) string {
	tok := s.saleReceiptToken(tenant, id)
	if tok == "" || s.PublicURL == "" {
		return ""
	}
	return strings.TrimRight(s.PublicURL, "/") + "/v1/sale-receipts/" + tok
}

// saleFromToken reads a receipt link's token: the business and the sale,
// when its signature holds.
func (s *Server) saleFromToken(tok string) (tenant, id uuid.UUID, ok bool) {
	body, mac, found := strings.Cut(tok, ".")
	if !found {
		return uuid.Nil, uuid.Nil, false
	}
	b, err := base64.RawURLEncoding.Strict().DecodeString(body)
	if err != nil || len(b) != 32 {
		return uuid.Nil, uuid.Nil, false
	}
	copy(tenant[:], b[:16])
	copy(id[:], b[16:])
	want := s.saleReceiptToken(tenant, id)
	if want == "" || subtle.ConstantTimeCompare([]byte(want), []byte(body+"."+mac)) != 1 {
		return uuid.Nil, uuid.Nil, false
	}
	return tenant, id, true
}

// saleReceipt is a sale's receipt as its page and PDF show it.
type saleReceipt struct {
	Business  string
	Reference string
	When      string
	Lines     []saleReceiptLine
	Total     string
	PaidHow   string
	// Given and Change: what the buyer gave for a cash sale and the change,
	// when the seller said (the counter, docs/spec/counter.md §7); "" else.
	Given, Change string
	PDF           string
}

type saleReceiptLine struct{ What, Price, Money string }

// paidHowWords says how a sale was paid: Cash, Transfer, POS, On credit.
func paidHowWords(how string) string {
	switch how {
	case stock.Cash:
		return "Cash"
	case stock.Transfer:
		return "Transfer"
	case stock.POS:
		return "POS"
	case stock.Credit:
		return "On credit"
	}
	return how
}

// publicSaleReceipt reads the sale a receipt link names; pgx.ErrNoRows
// for a link not signed, a sale undone or a link too old.
func (s *Server) publicSaleReceipt(r *http.Request) (saleReceipt, error) {
	tenant, id, ok := s.saleFromToken(chi.URLParam(r, "token"))
	if !ok || !s.Stock.Ready() {
		return saleReceipt{}, pgx.ErrNoRows
	}
	x, err := s.Stock.GetSale(r.Context(), tenant, id)
	if err != nil {
		return saleReceipt{}, err
	}
	if x.UndoneAt != nil || time.Since(x.SoldAt) > saleReceiptDays*24*time.Hour {
		return saleReceipt{}, pgx.ErrNoRows
	}
	rc := saleReceipt{Reference: x.Reference, When: x.SoldAt.In(lagosTZ).Format("2 Jan 2006, 15:04"), Total: invoicing.Naira(x.AmountKobo),
		PaidHow: paidHowWords(x.PaidHow), PDF: chi.URLParam(r, "token") + "/pdf"} // relative to the page
	if x.TenderedKobo != nil {
		rc.Given, rc.Change = invoicing.Naira(*x.TenderedKobo), invoicing.Naira(*x.TenderedKobo-x.AmountKobo)
	}
	for _, l := range x.Lines {
		rc.Lines = append(rc.Lines, saleReceiptLine{What: (stock.Item{Unit: l.Unit}).Quantity(l.Quantity) + " " + l.Item, Price: invoicing.Naira(l.PriceKobo) + " each",
			Money: invoicing.Naira(l.LineKobo)})
	}
	err = db.InTenantTx(r.Context(), s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&rc.Business)
	})
	return rc, err
}

// openSaleReceipt is GET /v1/sale-receipts/{token}: a sale's receipt, a
// plain printable page, for anyone with its link.
func (s *Server) openSaleReceipt(w http.ResponseWriter, r *http.Request) {
	if !s.limiter("sale-receipt:"+clientIP(r), time.Minute, 30).Allow() {
		writeErr(w, http.StatusTooManyRequests, "slow down")
		return
	}
	rc, err := s.publicSaleReceipt(r)
	if errors.Is(err, pgx.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.WriteHeader(http.StatusOK)
	_ = saleReceiptPage.Execute(w, rc)
}

// openSaleReceiptPDF is GET /v1/sale-receipts/{token}/pdf.
func (s *Server) openSaleReceiptPDF(w http.ResponseWriter, r *http.Request) {
	if !s.limiter("sale-receipt:"+clientIP(r), time.Minute, 30).Allow() {
		writeErr(w, http.StatusTooManyRequests, "slow down")
		return
	}
	rc, err := s.publicSaleReceipt(r)
	if errors.Is(err, pgx.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out, err := renderSaleReceipt(rc)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `inline; filename="receipt-`+rc.Reference+`.pdf"`)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Length", strconv.Itoa(len(out)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(out) //nolint:gosec // a PDF made here from the sale's own record, sent as application/pdf with nosniff
}

// renderSaleReceipt draws a sale's receipt on an A5 page, a page more for
// a long sale.
func renderSaleReceipt(rc saleReceipt) ([]byte, error) {
	d, err := pdf.New("Receipt " + rc.Reference)
	if err != nil {
		return nil, err
	}
	const left, right = 36.0, pdf.A5Width - 36.0
	width := right - left
	y := 54.0
	for _, l := range d.Wrap(rc.Business, 16, true, width-120) {
		d.Text(left, y, 16, l, true)
		y += 20
	}
	d.Text(left, y, 10, "Receipt", false)
	d.TextRight(right, 54, 11, rc.Reference, true)
	d.TextRight(right, 70, 9, rc.When, false)
	y += 14
	d.Line(left, y, right, y, 0.8)
	y += 24
	for _, l := range rc.Lines {
		if y > 520 {
			d.NewPage()
			y = 54
		}
		what := d.Wrap(l.What, 10, true, width-110)
		for i, w := range what {
			d.Text(left, y, 10, w, true)
			if i == 0 {
				d.TextRight(right, y, 10, l.Money, true)
			}
			y += 13
		}
		d.Gray(0.35)
		d.Text(left, y, 9, l.Price, false)
		d.Gray(0)
		y += 18
	}
	// The total, how it was paid and the closing line take about 100pt:
	// start a page for them rather than run off this one.
	if y > pdf.A5Height-142 {
		d.NewPage()
		y = 54
	}
	d.Line(left, y-6, right, y-6, 0.4)
	y += 14
	d.Text(left, y, 10, "Total", false)
	d.TextRight(right, y, 16, rc.Total, true)
	y += 22
	d.Text(left, y, 10, "Paid", false)
	d.TextRight(right, y, 10, rc.PaidHow, true)
	if rc.Given != "" {
		for _, row := range [][2]string{{"Given", rc.Given}, {"Change", rc.Change}} {
			y += 16
			d.Text(left, y, 10, row[0], false)
			d.TextRight(right, y, 10, row[1], false)
		}
	}
	y += 26
	d.Line(left, y, right, y, 0.4)
	y += 18
	d.Gray(0.35)
	d.Text(left, y, 8, "Sent with Taskiem by "+rc.Business+".", false)
	d.Gray(0)
	return d.Bytes()
}

const saleReceiptSource = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="robots" content="noindex">
<title>Receipt {{.Reference}} · {{.Business}}</title>
<style>
:root{color-scheme:light dark;--bg:#fafaf7;--fg:#1c1c1a;--muted:#5f5f5a;--card:#fff;--line:#e4e4de;--accent:#0f6b4f}
@media (prefers-color-scheme:dark){:root{--bg:#121211;--fg:#f1f1ec;--muted:#a9a9a2;--card:#1d1d1b;--line:#33332f;--accent:#3fb489}}
*{box-sizing:border-box}body{margin:0;background:var(--bg);color:var(--fg);font:16px/1.5 system-ui,-apple-system,"Segoe UI",Roboto,sans-serif}
main{max-width:28rem;margin:0 auto;padding:2rem 1rem}.card{background:var(--card);border:1px solid var(--line);border-radius:16px;padding:1.5rem}
h1{font-size:1.25rem;margin:0}.muted{color:var(--muted);font-size:.9rem;margin:0}.head{display:flex;justify-content:space-between;gap:1rem;align-items:flex-start;border-bottom:1px solid var(--line);padding-bottom:.75rem}
.ref{text-align:right}.ref b{display:block}table{width:100%;border-collapse:collapse;margin:.75rem 0}td{padding:.4rem 0;vertical-align:top;border-bottom:1px solid var(--line)}
td.money{text-align:right;white-space:nowrap;font-weight:600;padding-left:1rem}td small{display:block;color:var(--muted)}
.total{display:flex;justify-content:space-between;align-items:baseline;margin-top:.5rem}.total b{font-size:1.5rem}
.paid{display:flex;justify-content:space-between;margin-top:.25rem}.foot{margin-top:1.25rem;color:var(--muted);font-size:.8rem}
a{color:var(--accent);font-weight:600}
@media print{:root{--bg:#fff;--fg:#000;--muted:#444;--card:#fff;--line:#ccc}main{padding:0}.card{border:0;padding:0}.noprint{display:none}}
</style></head><body><main><div class="card">
<div class="head"><div><h1>{{.Business}}</h1><p class="muted">Receipt</p></div><div class="ref"><b>{{.Reference}}</b><span class="muted">{{.When}}</span></div></div>
<table>{{range .Lines}}<tr><td>{{.What}}<small>{{.Price}}</small></td><td class="money">{{.Money}}</td></tr>{{end}}</table>
<div class="total"><span>Total</span><b>{{.Total}}</b></div>
<div class="paid"><span class="muted">Paid</span><span>{{.PaidHow}}</span></div>
{{if .Given}}<div class="paid"><span class="muted">Given</span><span>{{.Given}}</span></div>
<div class="paid"><span class="muted">Change</span><span>{{.Change}}</span></div>{{end}}
<p class="foot">Sent with Taskiem by {{.Business}}. <a class="noprint" href="{{.PDF}}">Save as PDF</a></p>
</div></main></body></html>`

var saleReceiptPage = template.Must(template.New("sale-receipt").Parse(saleReceiptSource))
