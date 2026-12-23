package list_mine

import (
	"context"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/ports/in"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
)

type UseCase struct {
	coinvests     out.CoinvestRepository
	contributions out.ContributionRepository
}

func New(coinvests out.CoinvestRepository, contributions out.ContributionRepository) *UseCase {
	return &UseCase{coinvests: coinvests, contributions: contributions}
}

func (uc *UseCase) Execute(ctx context.Context, organizerID uuid.UUID, archived bool) ([]in.MineCoinvestRow, error) {
	items, err := uc.coinvests.ListByOrganizer(ctx, organizerID, archived)
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, 0, len(items))
	for _, c := range items {
		ids = append(ids, c.ID)
	}
	pending, err := uc.contributions.CountPendingByCoinvestIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	outRows := make([]in.MineCoinvestRow, 0, len(items))
	for _, c := range items {
		row := in.MineCoinvestRow{Coinvest: c}
		if s, ok := pending[c.ID]; ok {
			row.PendingContributionCount = s.Count
			row.PendingContributionAmount = s.Amount
			row.RefundPendingCount = s.RefundCount
			row.RefundPendingAmount = s.RefundAmount
		}
		outRows = append(outRows, row)
	}
	return outRows, nil
}
