package list_contributions

import (
	"context"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain/contribution"
	"github.com/soinvest/soinvest/backend/internal/domain/user"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
	"github.com/soinvest/soinvest/backend/internal/usecase/lotaccess"
)

type UseCase struct {
	contributions out.ContributionRepository
	coinvests     out.CoinvestRepository
}

func New(coinvests out.CoinvestRepository, contributions out.ContributionRepository) *UseCase {
	return &UseCase{coinvests: coinvests, contributions: contributions}
}

func (uc *UseCase) Execute(ctx context.Context, coinvestID, actorID uuid.UUID, role user.Role) ([]*contribution.Contribution, error) {
	c, err := uc.coinvests.FindByID(ctx, coinvestID)
	if err != nil {
		return nil, err
	}
	if err := lotaccess.Check(ctx, c, actorID, role, uc.contributions); err != nil {
		return nil, err
	}
	items, err := uc.contributions.ListByCoinvest(ctx, coinvestID)
	if err != nil {
		return nil, err
	}
	if role != user.RoleInvestor {
		return items, nil
	}
	own := make([]*contribution.Contribution, 0)
	for _, item := range items {
		if item.InvestorID == actorID {
			own = append(own, item)
		}
	}
	return own, nil
}
