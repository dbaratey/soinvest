package list_club_lots

import (
	"context"

	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
)

type UseCase struct {
	coinvests out.CoinvestRepository
}

func New(coinvests out.CoinvestRepository) *UseCase {
	return &UseCase{coinvests: coinvests}
}

func (uc *UseCase) Execute(ctx context.Context, archived bool) ([]*coinvest.CoinvestResale, error) {
	return uc.coinvests.ListForClub(ctx, archived)
}
