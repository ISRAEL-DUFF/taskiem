package api

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/alerts"
)

// What waits for a second person (four-eyes: a version, an approval
// policy, a Git-led connection) is told to those who may give the yes, and
// the answer to who asked: in the app's bell, and on the chat or email each
// chose for setup problems (alerts.TellPeople). docs/governance.md.

// personTx is a person's name, or their email before the @; "Somebody"
// when they are not a user (an embed's end user).
func personTx(ctx context.Context, tx pgx.Tx, user uuid.UUID) string {
	var name string
	_ = tx.QueryRow(ctx, `SELECT COALESCE(NULLIF(name, ''), split_part(email, '@', 1)) FROM users WHERE id = $1`, user).Scan(&name)
	if name == "" {
		return "Somebody"
	}
	return name
}

// tellSecondTx tells those who hold perm that something waits for one of
// them, but not those who may not decide it (not); group is the thing, for
// the bell to keep repeats of it as one item.
func (s *Server) tellSecondTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, perm string, not []uuid.UUID, kind, group, title, body, link string) error {
	who, err := holdersTx(ctx, tx, perm)
	if err != nil {
		return err
	}
	who = slices.DeleteFunc(who, func(u uuid.UUID) bool { return slices.Contains(not, u) })
	_, _, err = alerts.TellPeople(ctx, tx, tenant, who, alerts.Alert{Kind: kind, Dedup: uuid.NewString(), Group: group, Title: title, Body: body, Link: link})
	return err
}

// tellAskerTx tells who asked what was decided; nobody when they decided
// it themselves, or are not a member (an embed's end user, an API key).
func (s *Server) tellAskerTx(ctx context.Context, tx pgx.Tx, tenant, asker, decider uuid.UUID, kind, group, title, body, link string) error {
	if asker == uuid.Nil || asker == decider {
		return nil
	}
	_, _, err := alerts.TellPeople(ctx, tx, tenant, []uuid.UUID{asker}, alerts.Alert{Kind: kind, Dedup: uuid.NewString(), Group: group, Title: title, Body: body, Link: link})
	return err
}

// becauseWords is a decision's reason, as its own sentence.
func becauseWords(reason string) string {
	if reason = strings.TrimSpace(reason); reason == "" {
		return "No reason was given."
	}
	return "The reason: " + reason
}

// publishNamesTx is a workflow's name and who wrote a version of it.
func publishNamesTx(ctx context.Context, tx pgx.Tx, wf uuid.UUID, v int) (name string, author uuid.UUID, err error) {
	var by *string
	err = tx.QueryRow(ctx, `SELECT w.name, taskiem_actor_human(v.created_by) FROM workflows w JOIN workflow_versions v ON v.workflow_id = w.id AND v.version = $2 WHERE w.id = $1`, wf, v).Scan(&name, &by)
	if err == nil && by != nil {
		author, _ = uuid.Parse(*by)
	}
	return name, author, err
}

// tellPublishWaitsTx tells those who may publish that version v of wf
// waits for one of them: not who asked, nor who wrote it.
func (s *Server) tellPublishWaitsTx(ctx context.Context, tx pgx.Tx, tenant, wf uuid.UUID, v int, asker uuid.UUID) error {
	name, author, err := publishNamesTx(ctx, tx, wf, v)
	if err != nil {
		return err
	}
	return s.tellSecondTx(ctx, tx, tenant, PermWorkflowPublish, []uuid.UUID{asker, author}, "publish_waiting", wf.String(), name+" waits for you to publish it",
		fmt.Sprintf("%s asked to publish version %d. Read what it changes on Approvals, then publish it or reject it.", personTx(ctx, tx, asker), v), "/approvals")
}

// closePublishTx closes the request to publish version v of wf, when it
// was published without it, and tells who asked.
func (s *Server) closePublishTx(ctx context.Context, tx pgx.Tx, tenant, wf uuid.UUID, v int, by *uuid.UUID) error {
	rows, err := tx.Query(ctx, `UPDATE publish_requests SET status = 'withdrawn', decided_at = now() WHERE workflow_id = $1 AND version = $2 AND status = 'pending' RETURNING requested_by`, wf, v)
	if err != nil {
		return err
	}
	askers, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	var who uuid.UUID
	if by != nil {
		who = *by
	}
	for _, asker := range askers {
		if err := s.tellPublishDecidedTx(ctx, tx, tenant, wf, v, asker, who, true, ""); err != nil {
			return err
		}
	}
	return nil
}

// tellPublishDecidedTx tells who asked to publish version v of wf that it
// was published, or rejected and why.
func (s *Server) tellPublishDecidedTx(ctx context.Context, tx pgx.Tx, tenant, wf uuid.UUID, v int, asker, decider uuid.UUID, approve bool, reason string) error {
	name, _, err := publishNamesTx(ctx, tx, wf, v)
	if err != nil {
		return err
	}
	link := "/workflows/" + wf.String()
	if approve {
		return s.tellAskerTx(ctx, tx, tenant, asker, decider, "publish_approved", wf.String(), name+" is published",
			fmt.Sprintf("Version %d, which you asked to publish, is published.", v), link)
	}
	return s.tellAskerTx(ctx, tx, tenant, asker, decider, "publish_rejected", wf.String(), name+" was not published",
		fmt.Sprintf("%s rejected version %d, which you asked to publish. %s", personTx(ctx, tx, decider), v, becauseWords(reason)), link)
}

// lagosDate is a day in Lagos: "3 January 2027".
func lagosDate(t time.Time) string { return t.In(lagos()).Format("2 January 2006") }
