package reject_coinvest

import (
	"context"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain/audit"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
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

func (uc *UseCase) Execute(ctx context.Context, coinvestID uuid.UUID, note string) (*coinvest.CoinvestResale, error) {
	var result *coinvest.CoinvestResale
	err := uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		c, err := uc.coinvests.FindByIDForUpdate(ctx, coinvestID)
		if err != nil {
			return err
		}
		from := string(c.Status)
		now := uc.clock.Now().UTC()
		if err := c.Reject(note, now); err != nil {
			return err
		}
		if err := uc.coinvests.Update(ctx, c); err != nil {
			return err
		}
		if err := uc.coinvests.AddStatusHistory(ctx, &coinvest.StatusHistoryEntry{
			ID: uuid.New(), CoinvestID: c.ID, Status: c.Status, Note: c.RejectionNote, CreatedAt: now,
		}); err != nil {
			return err
		}
		uc.audit.Status(ctx, audit.ActionCoinvestStatus, audit.EntityCoinvest, c.ID, from, string(c.Status), map[string]any{
			"lot_number": c.LotNumber, "note": c.RejectionNote,
		})
		result = c
		return nil
	})
	return result, err
}
