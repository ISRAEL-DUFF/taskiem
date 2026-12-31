package api

// Paying by voice (docs/spec/voice.md §38): "send 2k to @mum" said to the
// microphone prepares a payment; the app then shows it with what was heard
// and asks for the PIN, the fingerprint or the passkey. Voice never
// authorises. The payment waits one hour: after it, every way to confirm
// is refused (confirmCheckTx, 409 ran_out), and POST …/again prepares it
// afresh, its account checked again.

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/notices"
	"github.com/israel-duff/taskiem/engine/saved"
)

// voicePayWaits is how long a payment said by voice can be confirmed.
const voicePayWaits = time.Hour

// voicePayStillWaits leaves out of what waits to be sorted (voice_commands
// v) a payment that was sent, cancelled, or ran out.
const voicePayStillWaits = ` AND NOT (v.state = 'ready_to_pay' AND v.made_kind = 'payment' AND NOT v.twice AND EXISTS (SELECT 1 FROM payments pw
	WHERE pw.tenant_id = v.tenant_id AND pw.id = v.made_id AND (pw.status <> 'prepared' OR pw.expires_at <= now())))`

// paymentVoice is what was said for a payment, as its sheet shows it.
type paymentVoice struct {
	Command uuid.UUID `json:"command"`
	Heard   string    `json:"heard"`
	SaidAt  time.Time `json:"said_at"`
	// Check: the amount is far from the usual, in words; "" when not.
	Check string `json:"check,omitempty"`
	// Account is the account number in full, or a purchase's phone, meter
	// or smartcard number, for one said (not a saved thing's): checked by
	// eye before it is paid. SaveAs, once paid,
	// the name to keep it by; "" when it is not to be offered.
	Account string `json:"account,omitempty"`
	SaveAs  string `json:"save_as,omitempty"`
}

// voicePayment is how the payment a command made stands.
type voicePayment struct {
	Status     string     `json:"status"`
	AmountKobo int64      `json:"amount_kobo"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	RanOut     bool       `json:"ran_out"`
	// warnings are those of a typed payment, said in the chat it came from
	// (voiceLoad).
	warnings []string
}

// voicePayChatNotes are what a chat says under a payment ready by voice:
// its warnings, and until when it waits.
func voicePayChatNotes(v VoiceCommand) []string {
	if v.Payment == nil || v.Payment.Status != "prepared" || v.Payment.RanOut {
		return nil
	}
	notes := slices.Clone(v.Payment.warnings)
	if v.Payment.ExpiresAt != nil {
		notes = append(notes, "It waits until "+v.Payment.ExpiresAt.In(lagos()).Format("15:04")+", then it runs out.")
	}
	return notes
}

// voicePayWarnTx sets the warnings of v's payment, while it waits.
func voicePayWarnTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, v *VoiceCommand) error {
	if v.State != "ready_to_pay" || v.Payment == nil || v.Payment.Status != "prepared" || v.MadeID == nil {
		return nil
	}
	x, err := scanPayment(tx.QueryRow(ctx, `SELECT `+paymentCols+` FROM payments WHERE tenant_id = $1 AND id = $2`, tenant, *v.MadeID))
	if err != nil {
		return err
	}
	if x.Again, err = paidAgainTx(ctx, tx, tenant, x); err != nil {
		return err
	}
	v.Payment.warnings = payWarnings(lang.EN, x)
	return nil
}

// voicePaymentWaitsTx starts a payment's hour.
func voicePaymentWaitsTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	_, err := tx.Exec(ctx, `UPDATE payments SET expires_at = now() + $2::interval WHERE id = $1 AND status = 'prepared'`, id, voicePayWaits.String())
	return err
}

// voicePrepared is the payment the chat's words link to, when the person
// just prepared it and no other command made it; ok is false for one that
// is only shown.
func (s *Server) voicePrepared(ctx context.Context, tenant uuid.UUID, actor string, said []string) (payment, bool) {
	m := voicePaymentLink.FindStringSubmatch(strings.Join(said, "\n"))
	if m == nil {
		return payment{}, false
	}
	var x payment
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		x, err = scanPayment(tx.QueryRow(ctx, `SELECT `+paymentCols+` FROM payments WHERE id = $1 AND status = 'prepared' AND prepared_by = $2
			AND created_at > now() - $3::interval AND NOT EXISTS (SELECT 1 FROM voice_commands v WHERE v.tenant_id = payments.tenant_id AND v.made_kind = 'payment' AND v.made_id = payments.id)`,
			uuid.MustParse(m[1]), actor, voiceReadTimeout.String()))
		return err
	})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		s.Logger.Warn("voice: the payment prepared", "err", err)
	}
	return x, err == nil
}

// voicePaymentReplacedTx puts x in the place of the voice payment was: the
// command that made it follows the new one. Prepared again (fresh), the old
// is let go and the new one has an hour of its own; to another account of
// the same Smarto, it has what was left of the first's.
func voicePaymentReplacedTx(ctx context.Context, tx pgx.Tx, was uuid.UUID, x *payment, fresh bool) error {
	if fresh {
		tag, err := tx.Exec(ctx, `UPDATE payments SET status = 'cancelled', finished_at = now() WHERE id = $1 AND status = 'prepared'`, was)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			// Prepared again twice at once: one is enough.
			return refusePay(http.StatusConflict, "not_prepared", "This payment was prepared again already.")
		}
		if err := voicePaymentWaitsTx(ctx, tx, x.ID); err != nil {
			return err
		}
	} else if _, err := tx.Exec(ctx, `UPDATE payments n SET expires_at = o.expires_at FROM payments o WHERE n.id = $1 AND o.id = $2 AND o.expires_at IS NOT NULL`, x.ID, was); err != nil {
		return err
	}
	if err := tx.QueryRow(ctx, `SELECT expires_at FROM payments WHERE id = $1`, x.ID).Scan(&x.ExpiresAt); err != nil {
		return err
	}
	if x.ExpiresAt == nil {
		return nil
	}
	_, err := tx.Exec(ctx, `UPDATE voice_commands SET made_id = $2, state = 'ready_to_pay', warned_at = NULL, updated_at = now()
		WHERE made_kind = 'payment' AND made_id = $1 AND state IN ('ready_to_pay', 'nothing')`, was, x.ID)
	return err
}

// voicePayAgainFor is how long after it ran out a payment said can be
// prepared again from its voice note.
const voicePayAgainFor = 24 * time.Hour

// voicePaymentsSettledTx closes a person's commands whose payment is done
// with: sent when it was paid or tried, nothing to do when it was cancelled,
// or a day after it ran out. Their recordings are then kept only as long as
// any other's. One that has just run out is told in the bell, once.
func voicePaymentsSettledTx(ctx context.Context, tx pgx.Tx, tenant, user uuid.UUID) error {
	if _, err := tx.Exec(ctx, `UPDATE voice_commands v SET state = CASE WHEN p.status IN ('prepared', 'cancelled') THEN 'nothing' ELSE 'sent' END,
		sorted_at = now(), updated_at = now()
		FROM payments p WHERE v.tenant_id = $1 AND v.user_id = $2 AND v.state = 'ready_to_pay' AND v.made_kind = 'payment'
		  AND p.tenant_id = v.tenant_id AND p.id = v.made_id
		  AND (p.status IN ('paid', 'failed', 'rejected', 'cancelled', 'reversed') OR p.status = 'prepared' AND p.expires_at <= now() - $3::interval)`,
		tenant, user, voicePayAgainFor.String()); err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `UPDATE voice_commands v SET warned_at = now()
		FROM payments p WHERE v.tenant_id = $1 AND v.user_id = $2 AND v.state = 'ready_to_pay' AND v.made_kind = 'payment' AND v.warned_at IS NULL
		  AND p.tenant_id = v.tenant_id AND p.id = v.made_id AND p.status = 'prepared' AND p.expires_at <= now()
		RETURNING p.id, p.payee_title, p.amount_kobo`, tenant, user)
	if err != nil {
		return err
	}
	type gone struct {
		id    uuid.UUID
		payee string
		kobo  int64
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (gone, error) {
		var g gone
		return g, r.Scan(&g.id, &g.payee, &g.kobo)
	})
	if err != nil {
		return err
	}
	for _, g := range out {
		if err := notices.AddTx(ctx, tx, tenant, []uuid.UUID{user}, notices.Notice{Kind: "voice_pay_ran_out",
			Title: "Your payment of " + naira(g.kobo) + " to " + g.payee + " ran out",
			Body:  "A payment you say waits 1 hour. Nothing was sent. Open it to prepare it again.",
			Link:  "/payments/" + g.id.String(), Group: "voice_pay_ran_out:" + g.id.String()}); err != nil {
			return err
		}
	}
	return nil
}

// voiceWithPaymentsTx sets how each command's payment stands now.
func voiceWithPaymentsTx(ctx context.Context, tx pgx.Tx, vs []VoiceCommand) error {
	var ids []uuid.UUID
	for _, v := range vs {
		if v.MadeKind == "payment" && v.MadeID != nil {
			ids = append(ids, *v.MadeID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := tx.Query(ctx, `SELECT id, status, amount_kobo, expires_at, status = 'prepared' AND COALESCE(expires_at <= now(), false) FROM payments WHERE id = ANY ($1)`, ids)
	if err != nil {
		return err
	}
	by := map[uuid.UUID]*voicePayment{}
	for rows.Next() {
		var id uuid.UUID
		var x voicePayment
		if err := rows.Scan(&id, &x.Status, &x.AmountKobo, &x.ExpiresAt, &x.RanOut); err != nil {
			rows.Close()
			return err
		}
		by[id] = &x
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for i := range vs {
		if vs[i].MadeKind == "payment" && vs[i].MadeID != nil {
			vs[i].Payment = by[*vs[i].MadeID]
		}
	}
	return nil
}

// paymentVoiceTx is what was said for a payment, to one who may see the
// command (their own, or everyone's for who checks the records); nil when
// it was not said by voice.
func (s *Server) paymentVoiceTx(ctx context.Context, tx pgx.Tx, p *Principal, x payment) (*paymentVoice, error) {
	if x.ExpiresAt == nil {
		return nil, nil
	}
	where, args := voiceVisible(p)
	args = append(args, x.ID)
	n := "$2"
	if len(args) == 3 {
		n = "$3"
	}
	var out paymentVoice
	var words map[string]any
	err := tx.QueryRow(ctx, `SELECT v.id, v.said_at, v.words FROM voice_commands v WHERE `+where+` AND v.made_kind = 'payment' AND v.made_id = `+n+` LIMIT 1`, args...).
		Scan(&out.Command, &out.SaidAt, &words)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if words != nil {
		w, err := s.Store.PII.OpenTx(ctx, tx, p.TenantID, words)
		if err != nil {
			return nil, err
		}
		out.Heard, _ = w.(string)
	}
	if x.SavedID == nil && x.RiderID == nil && x.StaffID == nil && len(x.sealed) > 0 {
		n, err := s.Store.PII.OpenTx(ctx, tx, p.TenantID, x.sealed)
		if err != nil {
			return nil, err
		}
		out.Account, _ = n.(string)
		if x.Kind == "bill" && x.Payee != saved.Masked(out.Account) {
			// A saved thing's number, found by its name.
			out.Account = ""
		}
	}
	out.Check, err = voicePayCheckTx(ctx, tx, p.TenantID, x)
	return &out, err
}

const (
	// voicePayUsual is how many payments make a usual amount, and
	// voicePayMuchMore how many times it is much more.
	voicePayUsual    = 5
	voicePayMuchMore = 5
)

// voicePayCheckTx says when an amount said is far over what the business
// usually sends (the middle of its payments of the last 90 days), or, with
// too few to know, over its big figure (D21): a nought misheard is the
// likeliest mistake.
func voicePayCheckTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, x payment) (string, error) {
	var n int
	var usual *float64
	if err := tx.QueryRow(ctx, `SELECT count(*), percentile_cont(0.5) WITHIN GROUP (ORDER BY amount_kobo) FROM payments
		WHERE tenant_id = $1 AND kind = $2 AND status = 'paid' AND created_at > now() - interval '90 days'`, tenant, x.Kind).Scan(&n, &usual); err != nil {
		return "", err
	}
	if n >= voicePayUsual && usual != nil {
		if float64(x.AmountKobo) >= *usual*voicePayMuchMore {
			return "Much more than you usually send. Check the amount.", nil
		}
		return "", nil
	}
	set, err := voiceSettingsTx(ctx, tx, tenant)
	if err != nil {
		return "", err
	}
	big := int64(voiceBigFigureKobo)
	if set.BigFigureKobo != nil {
		big = *set.BigFigureKobo
	}
	if big > 0 && x.AmountKobo > big {
		return "A big amount. Check it was heard right.", nil
	}
	return "", nil
}
