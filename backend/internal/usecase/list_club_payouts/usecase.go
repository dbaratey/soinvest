package list_club_payouts

import (
	"context"

	"github.com/soinvest/soinvest/backend/internal/domain/payout"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
)

type UseCase struct {
	payouts out.PayoutRepository
}

func New(payouts out.PayoutRepository) *UseCase {
	return &UseCase{payouts: payouts}
}

func (uc *UseCase) Execute(ctx context.Context) ([]*payout.Payout, error) {
	return uc.payouts.ListByRole(ctx, payout.RoleClub)
}
