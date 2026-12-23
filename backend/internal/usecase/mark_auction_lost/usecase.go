package mark_auction_lost

import (
	"context"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/audit"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
	"github.com/soinvest/soinvest/backend/internal/domain/contribution"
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

func (uc *UseCase) Execute(ctx context.Context, coinvestID, organizerID uuid.UUID) (*coinvest.CoinvestResale, error) {
	var result *coinvest.CoinvestResale
	err := uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		c, err := uc.coinvests.FindByIDForUpdate(ctx, coinvestID)
		if err != nil {
			return err
		}
		if c.OrganizerID != organizerID {
			return domain.ErrForbidden
		}
		from := string(c.Status)
		now := uc.clock.Now().UTC()
		if err := c.MarkAuctionLost(now); err != nil {
			return err
		}
		confirmed, err := uc.contributions.ListConfirmedByCoinvest(ctx, c.ID)
		if err != nil {
			return err
		}
		for _, contrib := range confirmed {
			fromC := string(contrib.Status)
			if err := contrib.MarkRefundPending(now); err != nil {
				return err
			}
			if err := uc.contributions.Update(ctx, contrib); err != nil {
				return err
			}
			uc.audit.Status(ctx, audit.ActionContributionStatus, audit.EntityContribution, contrib.ID, fromC, string(contrib.Status), map[string]any{
				"coinvest_id": c.ID.String(), "amount": contrib.Amount,
			})
		}
		all, err := uc.contributions.ListByCoinvest(ctx, c.ID)
		if err != nil {
			return err
		}
		for _, contrib := range all {
			if contrib.Status == contribution.StatusPending {
				fromC := string(contrib.Status)
				if err := contrib.Reject(now); err != nil {
					return err
				}
				if err := uc.contributions.Update(ctx, contrib); err != nil {
					return err
				}
				uc.audit.Status(ctx, audit.ActionContributionStatus, audit.EntityContribution, contrib.ID, fromC, string(contrib.Status), map[string]any{
					"coinvest_id": c.ID.String(), "amount": contrib.Amount, "reason": "auction_lost",
				})
			}
		}
		if err := uc.coinvests.Update(ctx, c); err != nil {
			return err
		}
		if err := uc.coinvests.AddStatusHistory(ctx, &coinvest.StatusHistoryEntry{
			ID: uuid.New(), CoinvestID: c.ID, Status: c.Status, Note: "Торги проиграны, возвраты инвесторам", CreatedAt: now,
		}); err != nil {
			return err
		}
		uc.audit.Status(ctx, audit.ActionCoinvestStatus, audit.EntityCoinvest, c.ID, from, string(c.Status), map[string]any{
			"lot_number": c.LotNumber,
		})
		result = c
		return nil
	})
	return result, err
}
