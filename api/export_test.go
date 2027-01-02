package api

import (
	"context"
	"maps"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Internals the external tests reach.
var (
	SafeReturn  = safeReturn
	UnitsCalled = unitsCalled
)

// BillOut is a bill as link@1 gives it to a workflow.
var BillOut = billOut

// CheckOldColumnsAll is the storefront sweep's old-columns check of every
// business with a catalogue.
func (s *Server) CheckOldColumnsAll(ctx context.Context) error { return s.checkOldColumnsAll(ctx) }

// FailShopRefresh makes every refresh of a shop's copy fail (or not).
func (s *Server) FailShopRefresh(on bool) { s.failShopRefresh = on }

// WaitBackground waits for work done after answering (reset emails).
func (s *Server) WaitBackground() { s.bg.Wait() }

// GroupTickRuns is how many times live connections recomputed a group's
// ticks.
func (s *Server) GroupTickRuns() int64 { return s.groupTickRuns.Load() }

// SetUSSDStart replaces how the USSD hand-off starts runs (a slow engine).
func (s *Server) SetUSSDStart(fn func(context.Context, runtime.StartRequest) (runtime.RunRef, bool, error)) {
	s.ussd.start = fn
}

// ChatChannel is a chat channel, for a test's fakes.
type ChatChannel = chatChannel

// EditOnPhone changes one phone's copy of an edited message (message_edits.go).
func EditOnPhone(ctx context.Context, ch ChatChannel, channel, addr, id string, edited, followUp whatsapp.Message) (bool, error) {
	return editOnPhone(ctx, ch, phoneCopy{channel: channel, addr: addr, id: id}, edited, followUp)
}

// PreviewAnyPort lets link previews reach a test's local page.
func (s *Server) PreviewAnyPort() { s.previewAnyPort = true }

// SetPreviewClock sets the clock of the composer's held previews.
func (s *Server) SetPreviewClock(fn func() time.Time) { s.previewClock = fn }

// HeldPreviews is how many of the composer's previews are held now.
func (s *Server) HeldPreviews() int { return s.holds.Len(s.now()) }

// BillsDueLine is the morning summary's line on linked suppliers' bills.
func (s *Server) BillsDueLine(ctx context.Context, tenant uuid.UUID) string {
	return s.billsDueDailyLine(ctx, lang.EN, tenant)
}

// WriteLinkedOrder writes one linked order into its seller's business, as
// the worker does for each it claims (two workers may run at once).
func (s *Server) WriteLinkedOrder(ctx context.Context, buyer, id uuid.UUID) error {
	return s.writeLinkedOrder(ctx, buyer, id)
}

// ResetLimiters forgets every in-memory limit (a test that waits hours).
func (s *Server) ResetLimiters() {
	s.limiters.mu.Lock()
	s.limiters.m, s.limiters.shared = nil, nil
	s.limiters.mu.Unlock()
}

// SetClosedReplyFault fails every closed reply after it is claimed (nil:
// none fails).
func (s *Server) SetClosedReplyFault(fn func() error) { s.closedReplyFault = fn }

// OpenBetween is how long hours were open between two times.
var OpenBetween = openBetween

// WarnTransfer says whether words ask for a transfer to a personal account.
var WarnTransfer = warnTransfer

// LiveConnect and LiveClose open and close one of a person's live
// connections as GET /v1/me/live does.
func (s *Server) LiveConnect(ctx context.Context, person, conn uuid.UUID, front bool) error {
	return s.liveConnect(ctx, person, conn, front)
}

func (s *Server) LiveClose(person, conn uuid.UUID) { s.liveClose(person, conn) }

// FillLimiters fills the in-memory limiters to their most (memory
// pressure), with keys of a kind no route uses.
func (s *Server) FillLimiters() {
	for i := range maxLimiters {
		s.limiter("test-fill:"+uuid.NewString()+string(rune(i%10+'0')), time.Hour, 1)
	}
}

// SetGroupLinkJoinsPerHour changes how many may join one group by its link
// in an hour, answering a function that puts it back.
func SetGroupLinkJoinsPerHour(n int) func() {
	old := groupLinkJoinsPerHour
	groupLinkJoinsPerHour = n
	return func() { groupLinkJoinsPerHour = old }
}

// SetPeopleListPage changes how many chats a page of the lists answers,
// answering a function that puts it back.
func SetPeopleListPage(n int) func() {
	old := peopleListPage
	peopleListPage = n
	return func() { peopleListPage = old }
}

// SetPageToolWait sets how long a page's view waits for a tool it started.
func SetPageToolWait(d time.Duration) func() {
	old := pageToolWait
	pageToolWait = d
	return func() { pageToolWait = old }
}

// VoiceFinish keeps what a reading of a command came to (a line, as
// state), as the reading holding claim would; false when it was dropped.
func (s *Server) VoiceFinish(ctx context.Context, tenant, user, id, claim uuid.UUID, state, line string) {
	s.voiceFinish(ctx, voiceJob{id: id, tenant: tenant, user: user, claim: claim, state: "heard"}, voiceEnd{state: state, line: line})
}

// VoiceCloseNames is the customer names a question about name offers
// user (B5).
func (s *Server) VoiceCloseNames(ctx context.Context, tenant, user uuid.UUID, name string) []VoiceChoice {
	return s.voiceCloseNames(ctx, voiceJob{tenant: tenant, user: user}, name)
}

// DeskBriefing is the morning briefing's lines (ecommerce §10.3) for a
// person, in l, for the day (the week to it, a Sunday), as the morning's
// summary sends them; money: they get the money summary.
func (s *Server) DeskBriefing(ctx context.Context, l lang.Tag, tenant, user uuid.UUID, day, now time.Time, money bool) ([]string, error) {
	var out []string
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) (err error) {
		out, err = s.deskBriefingLines(ctx, tx, l, tenant, user, day, now, money)
		return err
	})
	return out, err
}

// OpsPermissions is a copy of what each console route needs, for tests.
func OpsPermissions() map[string]ops.Permission { return maps.Clone(opsPermissions) }

// AppReceived is appReceived, and AppMoneyIn appMoneyIn, for the tests
// outside the package.
func (s *Server) AppReceived(ctx context.Context, tenant, id uuid.UUID, r invoicing.Received) error {
	return s.appReceived(ctx, tenant, id, r)
}

func (s *Server) AppMoneyIn(ctx context.Context, tenant, id, entry uuid.UUID, amount int64) error {
	return s.appMoneyIn(ctx, tenant, id, entry, amount)
}

// SetWaAppWait is how long an app's form waits; it gives the way back.
func SetWaAppWait(d time.Duration) func() {
	had := waAppWait
	waAppWait = d
	return func() { waAppWait = had }
}
