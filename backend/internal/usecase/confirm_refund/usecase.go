package confirm_refund

import (
	"context"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/audit"
	"github.com/soinvest/soinvest/backend/internal/domain/contribution"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
	"github.com/soinvest/soinvest/backend/internal/usecase/auditrec"
)

type UseCase struct {
	contributions out.ContributionRepository
	clock         out.Clock
	audit         *auditrec.Recorder
}

func New(contributions out.ContributionRepository, clock out.Clock, audit *auditrec.Recorder) *UseCase {
	return &UseCase{contributions: contributions, clock: clock, audit: audit}
}

func (uc *UseCase) Execute(ctx context.Context, contributionID, investorID uuid.UUID) (*contribution.Contribution, error) {
	contrib, err := uc.contributions.FindByID(ctx, contributionID)
	if err != nil {
		return nil, err
	}
	if contrib.InvestorID != investorID {
		return nil, domain.ErrForbidden
	}
	from := string(contrib.Status)
	now := uc.clock.Now().UTC()
	if err := contrib.ConfirmRefund(now); err != nil {
		return nil, err
	}
	if err := uc.contributions.Update(ctx, contrib); err != nil {
		return nil, err
	}
	uc.audit.Status(ctx, audit.ActionContributionStatus, audit.EntityContribution, contrib.ID, from, string(contrib.Status), map[string]any{
		"coinvest_id": contrib.CoinvestID.String(), "amount": contrib.Amount,
	})
	return contrib, nil
}
