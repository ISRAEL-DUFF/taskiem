package api

import (
	"context"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/jobwatch"
	"github.com/israel-duff/taskiem/engine/moneywatch"
)

// jobBegan and jobBeat write down that a job that moves or
// counts money started, and how each round of it went: one that stops
// raises an alarm (docs/runbooks/money-alarms.md).
func (s *Server) jobBegan(ctx context.Context, job string) {
	jobwatch.Began(ctx, s.Store.Pool, s.Logger, job)
}

func (s *Server) jobBeat(ctx context.Context, job string, errs ...error) {
	jobwatch.Beat(ctx, s.Store.Pool, s.Logger, job, errs...)
}

// closedWallet is the alarm to raise on closing a person's account, nil
// when they have no wallet or it is known to be empty. Moderators close an
// account without the person emptying their wallet first, as they must to
// delete it themselves (walletHolds): what is left is theirs still. Read
// before the account is closed, while its wallet can be asked.
func (s *Server) closedWallet(ctx context.Context, person uuid.UUID) (*moneywatch.Alarm, error) {
	why, _, err := s.walletHolds(ctx, person)
	if err != nil || why == "" {
		return nil, err
	}
	space, err := s.moneySpaceOf(ctx, person)
	if err != nil {
		return nil, err
	}
	m, err := s.receiveMoneyOf(ctx, space)
	if err != nil || m == nil || m.Mode != "live" {
		return nil, err
	}
	a := &moneywatch.Alarm{Kind: moneywatch.ClosedWallet, Ref: space.String(), Tenant: &space, Detail: map[string]string{"wallet": m.WalletID, "why": why}}
	if available, total, ok := s.receiveBalances(ctx, space); ok {
		kobo := max(available, total)
		a.AmountKobo = &kobo
	}
	return a, nil
}
