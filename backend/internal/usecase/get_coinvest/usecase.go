package get_coinvest

import (
	"context"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
	"github.com/soinvest/soinvest/backend/internal/domain/user"
	"github.com/soinvest/soinvest/backend/internal/ports/in"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
	"github.com/soinvest/soinvest/backend/internal/usecase/lotaccess"
)

type UseCase struct {
	coinvests     out.CoinvestRepository
	contributions out.ContributionRepository
}

func New(coinvests out.CoinvestRepository, contributions out.ContributionRepository) *UseCase {
	return &UseCase{coinvests: coinvests, contributions: contributions}
}

func (uc *UseCase) Execute(ctx context.Context, id, actorID uuid.UUID, role user.Role) (*in.CoinvestDetails, error) {
	c, err := uc.coinvests.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := lotaccess.Check(ctx, c, actorID, role, uc.contributions); err != nil {
		return nil, err
	}
	details := &in.CoinvestDetails{Coinvest: c}
	if c.Status == coinvest.StatusFunding {
		pending, err := uc.contributions.SumPendingAmount(ctx, c.ID)
		if err != nil {
			return nil, err
		}
		details.AvailableToApply = max(c.RemainingToPledge()-pending, 0)
	}
	return details, nil
}
