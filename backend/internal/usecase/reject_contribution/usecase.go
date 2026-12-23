package reject_contribution

import (
	"context"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/audit"
	"github.com/soinvest/soinvest/backend/internal/domain/contribution"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
	"github.com/soinvest/soinvest/backend/internal/usecase/auditrec"
	"github.com/soinvest/soinvest/backend/internal/usecase/contributionlock"
)

type UseCase struct {
	coinvests     out.CoinvestRepository
	contributions out.ContributionRepository
	tx            out.TxManager
	clock         out.Clock
	audit         *auditrec.Recorder
}

func New(coinvests out.CoinvestRepository, contributions out.ContributionRepository, tx out.TxManager, clock out.Clock, audit *auditrec.Recorder) *UseCase {
	return &UseCase{coinvests: coinvests, contributions: contributions, tx: tx, clock: clock, audit: audit}
}

func (uc *UseCase) Execute(ctx context.Context, contributionID, organizerID uuid.UUID) (*contribution.Contribution, error) {
	var result *contribution.Contribution
	err := uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		c, contrib, err := contributionlock.Load(ctx, contributionID, uc.coinvests, uc.contributions)
		if err != nil {
			return err
		}
		if c.OrganizerID != organizerID {
			return domain.ErrForbidden
		}
		from := string(contrib.Status)
		now := uc.clock.Now().UTC()
		if err := contrib.Reject(now); err != nil {
			return err
		}
		if err := uc.contributions.Update(ctx, contrib); err != nil {
			return err
		}
		uc.audit.Status(ctx, audit.ActionContributionStatus, audit.EntityContribution, contrib.ID, from, string(contrib.Status), map[string]any{
			"coinvest_id": c.ID.String(), "amount": contrib.Amount,
		})
		result = contrib
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
