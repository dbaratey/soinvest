package request_contribution

import (
	"context"

	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/audit"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
	"github.com/soinvest/soinvest/backend/internal/domain/contribution"
	"github.com/soinvest/soinvest/backend/internal/ports/in"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
	"github.com/soinvest/soinvest/backend/internal/usecase/auditrec"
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

func (uc *UseCase) Execute(ctx context.Context, input in.RequestContributionInput) (*contribution.Contribution, error) {
	var result *contribution.Contribution
	err := uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		c, err := uc.coinvests.FindByIDForUpdate(ctx, input.CoinvestID)
		if err != nil {
			return err
		}
		if c.Status != coinvest.StatusFunding {
			return domain.Invalid("Новые заявки принимаются только на этапе сбора задатка")
		}
		if !c.IsOpenForFunding(uc.clock.Now().UTC()) {
			return domain.Invalid("Срок сбора задатка по этому лоту истёк")
		}
		reservedPending, err := uc.contributions.SumPendingAmount(ctx, c.ID)
		if err != nil {
			return err
		}
		if err := c.AcceptsContributionAmount(input.Amount, reservedPending); err != nil {
			return err
		}
		now := uc.clock.Now().UTC()
		contrib, err := contribution.New(input.CoinvestID, input.InvestorID, input.Amount, c.DepositShareBps, now)
		if err != nil {
			return err
		}
		if err := uc.contributions.Create(ctx, contrib); err != nil {
			return err
		}
		uc.audit.Status(ctx, audit.ActionContributionStatus, audit.EntityContribution, contrib.ID, "", string(contrib.Status), map[string]any{
			"coinvest_id": c.ID.String(), "amount": contrib.Amount, "created": true,
		})
		result = contrib
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
