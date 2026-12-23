package confirm_payout

import (
	"context"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/audit"
	"github.com/soinvest/soinvest/backend/internal/domain/payout"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
	"github.com/soinvest/soinvest/backend/internal/usecase/auditrec"
)

// UseCase: организатор отмечает, что перевод по выплате отправлен.
type UseCase struct {
	coinvests out.CoinvestRepository
	payouts   out.PayoutRepository
	clock     out.Clock
	audit     *auditrec.Recorder
}

func New(coinvests out.CoinvestRepository, payouts out.PayoutRepository, clock out.Clock, audit *auditrec.Recorder) *UseCase {
	return &UseCase{coinvests: coinvests, payouts: payouts, clock: clock, audit: audit}
}

func (uc *UseCase) Execute(ctx context.Context, payoutID, organizerID uuid.UUID) (*payout.Payout, error) {
	p, err := uc.payouts.FindByID(ctx, payoutID)
	if err != nil {
		return nil, err
	}
	c, err := uc.coinvests.FindByID(ctx, p.CoinvestID)
	if err != nil {
		return nil, err
	}
	if c.OrganizerID != organizerID {
		return nil, domain.ErrForbidden
	}
	from := string(p.Status)
	now := uc.clock.Now().UTC()
	if err := p.MarkSent(now); err != nil {
		return nil, err
	}
	if err := uc.payouts.Update(ctx, p); err != nil {
		return nil, err
	}
	uc.audit.Status(ctx, audit.ActionPayoutStatus, audit.EntityPayout, p.ID, from, string(p.Status), map[string]any{
		"coinvest_id": p.CoinvestID.String(), "role": string(p.Role), "total": p.Total,
	})
	return p, nil
}
