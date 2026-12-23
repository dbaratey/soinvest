package get_timeline

import (
	"context"

	"github.com/google/uuid"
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

func (uc *UseCase) Execute(ctx context.Context, coinvestID, actorID uuid.UUID, role user.Role) ([]in.TimelineEntry, error) {
	c, err := uc.coinvests.FindByID(ctx, coinvestID)
	if err != nil {
		return nil, err
	}
	if err := lotaccess.Check(ctx, c, actorID, role, uc.contributions); err != nil {
		return nil, err
	}
	hist, err := uc.coinvests.ListStatusHistory(ctx, coinvestID)
	if err != nil {
		return nil, err
	}
	out := make([]in.TimelineEntry, 0, len(hist))
	for _, h := range hist {
		out = append(out, in.TimelineEntry{
			Status:    h.Status,
			Note:      h.Note,
			CreatedAt: h.CreatedAt,
		})
	}
	return out, nil
}
