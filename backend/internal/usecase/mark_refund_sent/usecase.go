package mark_refund_sent

import (
	"context"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/audit"
	"github.com/soinvest/soinvest/backend/internal/domain/contribution"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
	"github.com/soinvest/soinvest/backend/internal/usecase/auditrec"
)

// UseCase: организатор отметил, что вернул вклад инвестору после проигранных торгов.
type UseCase struct {
	coinvests     out.CoinvestRepository
	contributions out.ContributionRepository
	clock         out.Clock
	audit         *auditrec.Recorder
}

func New(coinvests out.CoinvestRepository, contributions out.ContributionRepository, clock out.Clock, audit *auditrec.Recorder) *UseCase {
	return &UseCase{coinvests: coinvests, contributions: contributions, clock: clock, audit: audit}
}

func (uc *UseCase) Execute(ctx context.Context, contributionID, organizerID uuid.UUID) (*contribution.Contribution, error) {
	contrib, err := uc.contributions.FindByID(ctx, contributionID)
	if err != nil {
		return nil, err
	}
	c, err := uc.coinvests.FindByID(ctx, contrib.CoinvestID)
	if err != nil {
		return nil, err
	}
	if c.OrganizerID != organizerID {
		return nil, domain.ErrForbidden
	}
	from := string(contrib.Status)
	now := uc.clock.Now().UTC()
	if err := contrib.MarkRefundSent(now); err != nil {
		return nil, err
	}
	if err := uc.contributions.Update(ctx, contrib); err != nil {
		return nil, err
	}
	uc.audit.Status(ctx, audit.ActionContributionStatus, audit.EntityContribution, contrib.ID, from, string(contrib.Status), map[string]any{
		"coinvest_id": c.ID.String(), "amount": contrib.Amount, "refund_sent": true,
	})
	return contrib, nil
}
