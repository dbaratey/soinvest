package list_my_contributions

import (
	"context"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain/contribution"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
)

type UseCase struct {
	contributions out.ContributionRepository
}

func New(contributions out.ContributionRepository) *UseCase {
	return &UseCase{contributions: contributions}
}

func (uc *UseCase) Execute(ctx context.Context, investorID uuid.UUID) ([]*contribution.Contribution, error) {
	return uc.contributions.ListByInvestor(ctx, investorID)
}
