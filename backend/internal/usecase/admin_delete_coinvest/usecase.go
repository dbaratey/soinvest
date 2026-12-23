package admin_delete_coinvest

import (
	"context"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain/audit"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
	"github.com/soinvest/soinvest/backend/internal/usecase/auditrec"
)

type UseCase struct {
	coinvests out.CoinvestRepository
	audit     *auditrec.Recorder
}

func New(coinvests out.CoinvestRepository, audit *auditrec.Recorder) *UseCase {
	return &UseCase{coinvests: coinvests, audit: audit}
}

func (uc *UseCase) Execute(ctx context.Context, coinvestID uuid.UUID) error {
	c, err := uc.coinvests.FindByID(ctx, coinvestID)
	if err != nil {
		return err
	}
	meta := map[string]any{
		"lot_number": c.LotNumber, "object_name": c.ObjectName,
		"status": string(c.Status), "organizer_id": c.OrganizerID.String(),
	}
	if err := uc.coinvests.Delete(ctx, coinvestID); err != nil {
		return err
	}
	uc.audit.Write(ctx, audit.ActionCoinvestDelete, audit.EntityCoinvest, auditrec.ID(coinvestID), true, meta)
	return nil
}
