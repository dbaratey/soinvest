package list_payouts

import (
	"context"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain/payout"
	"github.com/soinvest/soinvest/backend/internal/domain/user"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
	"github.com/soinvest/soinvest/backend/internal/usecase/lotaccess"
)

type UseCase struct {
	payouts       out.PayoutRepository
	coinvests     out.CoinvestRepository
	contributions out.ContributionRepository
}

func New(coinvests out.CoinvestRepository, contributions out.ContributionRepository, payouts out.PayoutRepository) *UseCase {
	return &UseCase{coinvests: coinvests, contributions: contributions, payouts: payouts}
}

func (uc *UseCase) Execute(ctx context.Context, coinvestID, actorID uuid.UUID, role user.Role) ([]*payout.Payout, error) {
	c, err := uc.coinvests.FindByID(ctx, coinvestID)
	if err != nil {
		return nil, err
	}
	if err := lotaccess.Check(ctx, c, actorID, role, uc.contributions); err != nil {
		return nil, err
	}
	items, err := uc.payouts.ListByCoinvest(ctx, coinvestID)
	if err != nil {
		return nil, err
	}
	if role != user.RoleInvestor {
		return items, nil
	}
	own := make([]*payout.Payout, 0)
	for _, item := range items {
		if item.UserID == actorID && item.Role == payout.RoleInvestor {
			own = append(own, item)
		}
	}
	return own, nil
}
