package confirm_remainder

import (
	"context"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/audit"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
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
		if c.Status != coinvest.StatusRemainingFunding {
			return domain.Invalid("Остаток можно подтвердить только после победы на торгах")
		}
		fromC := string(contrib.Status)
		now := uc.clock.Now().UTC()
		if err := contrib.ConfirmRemainder(now); err != nil {
			return err
		}
		prevStatus := c.Status
		if err := c.AddConfirmedFunds(contrib.RemainderDue(), now); err != nil {
			return err
		}
		if err := uc.contributions.Update(ctx, contrib); err != nil {
			return err
		}
		if err := uc.coinvests.Update(ctx, c); err != nil {
			return err
		}
		uc.audit.Status(ctx, audit.ActionContributionStatus, audit.EntityContribution, contrib.ID, fromC, string(contrib.Status), map[string]any{
			"coinvest_id": c.ID.String(), "amount": contrib.Amount, "remainder": contrib.RemainderDue(),
		})
		if c.Status != prevStatus {
			if err := uc.coinvests.AddStatusHistory(ctx, &coinvest.StatusHistoryEntry{
				ID: uuid.New(), CoinvestID: c.ID, Status: c.Status, Note: "Собрана полная сумма", CreatedAt: now,
			}); err != nil {
				return err
			}
			uc.audit.Status(ctx, audit.ActionCoinvestStatus, audit.EntityCoinvest, c.ID, string(prevStatus), string(c.Status), map[string]any{
				"lot_number": c.LotNumber,
			})
		}
		result = contrib
		return nil
	})
	return result, err
}
