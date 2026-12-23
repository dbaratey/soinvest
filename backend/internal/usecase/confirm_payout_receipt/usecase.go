package confirm_payout_receipt

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/audit"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
	"github.com/soinvest/soinvest/backend/internal/domain/payout"
	"github.com/soinvest/soinvest/backend/internal/domain/user"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
	"github.com/soinvest/soinvest/backend/internal/usecase/auditrec"
)

// UseCase: получатель подтверждает получение выплаты (инвестор — свою, клуб — долю клуба).
type UseCase struct {
	coinvests out.CoinvestRepository
	payouts   out.PayoutRepository
	clock     out.Clock
	audit     *auditrec.Recorder
}

func New(coinvests out.CoinvestRepository, payouts out.PayoutRepository, clock out.Clock, audit *auditrec.Recorder) *UseCase {
	return &UseCase{coinvests: coinvests, payouts: payouts, clock: clock, audit: audit}
}

func (uc *UseCase) Execute(ctx context.Context, payoutID, userID uuid.UUID, callerRole user.Role) (*payout.Payout, error) {
	p, err := uc.payouts.FindByID(ctx, payoutID)
	if err != nil {
		return nil, err
	}
	switch p.Role {
	case payout.RoleInvestor:
		if p.UserID != userID {
			return nil, domain.ErrForbidden
		}
	case payout.RoleClub:
		if callerRole != user.RoleClub {
			return nil, domain.ErrForbidden
		}
	default:
		return nil, domain.ErrForbidden
	}
	from := string(p.Status)
	now := uc.clock.Now().UTC()
	if err := p.ConfirmReceipt(now); err != nil {
		return nil, err
	}
	if err := uc.payouts.Update(ctx, p); err != nil {
		return nil, err
	}
	uc.audit.Status(ctx, audit.ActionPayoutStatus, audit.EntityPayout, p.ID, from, string(p.Status), map[string]any{
		"coinvest_id": p.CoinvestID.String(), "role": string(p.Role), "total": p.Total,
	})
	if err := uc.maybeMarkDistributed(ctx, p.CoinvestID, now); err != nil {
		return nil, err
	}
	return p, nil
}

func (uc *UseCase) maybeMarkDistributed(ctx context.Context, coinvestID uuid.UUID, now time.Time) error {
	items, err := uc.payouts.ListByCoinvest(ctx, coinvestID)
	if err != nil {
		return err
	}
	investorCount := 0
	for _, x := range items {
		if x.Role != payout.RoleInvestor {
			continue
		}
		investorCount++
		if x.Status != payout.StatusPaid {
			return nil
		}
	}
	if investorCount == 0 {
		return nil
	}
	c, err := uc.coinvests.FindByID(ctx, coinvestID)
	if err != nil {
		return err
	}
	return uc.coinvests.AddStatusHistory(ctx, &coinvest.StatusHistoryEntry{
		ID:         uuid.New(),
		CoinvestID: coinvestID,
		Status:     c.Status,
		Note:       "Прибыль распределена: инвесторы подтвердили получение",
		CreatedAt:  now,
	})
}
