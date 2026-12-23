package mark_auction_won

import (
	"context"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/audit"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
	"github.com/soinvest/soinvest/backend/internal/ports/in"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
	"github.com/soinvest/soinvest/backend/internal/usecase/auditrec"
)

type UseCase struct {
	coinvests out.CoinvestRepository
	tx        out.TxManager
	clock     out.Clock
	audit     *auditrec.Recorder
}

func New(coinvests out.CoinvestRepository, tx out.TxManager, clock out.Clock, audit *auditrec.Recorder) *UseCase {
	return &UseCase{coinvests: coinvests, tx: tx, clock: clock, audit: audit}
}

func (uc *UseCase) Execute(ctx context.Context, input in.MarkAuctionWonInput) (*coinvest.CoinvestResale, error) {
	var result *coinvest.CoinvestResale
	err := uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		c, err := uc.coinvests.FindByIDForUpdate(ctx, input.CoinvestID)
		if err != nil {
			return err
		}
		if c.OrganizerID != input.OrganizerID {
			return domain.ErrForbidden
		}
		from := string(c.Status)
		now := uc.clock.Now().UTC()
		if err := c.MarkAuctionWon(input.ActualPurchase, now); err != nil {
			return err
		}
		if err := uc.coinvests.Update(ctx, c); err != nil {
			return err
		}
		note := "Торги выиграны, открыт сбор остатка"
		if c.Status == coinvest.StatusMoneyCollected {
			note = "Торги выиграны, полная сумма уже собрана"
		}
		if err := uc.coinvests.AddStatusHistory(ctx, &coinvest.StatusHistoryEntry{
			ID: uuid.New(), CoinvestID: c.ID, Status: c.Status, Note: note, CreatedAt: now,
		}); err != nil {
			return err
		}
		uc.audit.Status(ctx, audit.ActionCoinvestStatus, audit.EntityCoinvest, c.ID, from, string(c.Status), map[string]any{
			"lot_number": c.LotNumber, "actual_purchase": input.ActualPurchase,
		})
		result = c
		return nil
	})
	return result, err
}
