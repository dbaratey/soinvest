package list_my_payouts

import (
	"context"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain/payout"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
)

type UseCase struct {
	payouts out.PayoutRepository
}

func New(payouts out.PayoutRepository) *UseCase {
	return &UseCase{payouts: payouts}
}

func (uc *UseCase) Execute(ctx context.Context, userID uuid.UUID) ([]*payout.Payout, error) {
	return uc.payouts.ListByUser(ctx, userID)
}
