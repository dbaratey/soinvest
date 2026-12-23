package submit_for_review

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/audit"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
	"github.com/soinvest/soinvest/backend/internal/usecase/auditrec"
)

type UseCase struct {
	coinvests out.CoinvestRepository
	types     out.RequiredDocumentTypeRepository
	docs      out.DocumentRepository
	tx        out.TxManager
	clock     out.Clock
	audit     *auditrec.Recorder
}

func New(
	coinvests out.CoinvestRepository,
	types out.RequiredDocumentTypeRepository,
	docs out.DocumentRepository,
	tx out.TxManager,
	clock out.Clock,
	audit *auditrec.Recorder,
) *UseCase {
	return &UseCase{coinvests: coinvests, types: types, docs: docs, tx: tx, clock: clock, audit: audit}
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
		if err := uc.requireDocuments(ctx, c); err != nil {
			return err
		}
		from := string(c.Status)
		now := uc.clock.Now().UTC()
		if err := c.SubmitForReview(now); err != nil {
			return err
		}
		if err := uc.coinvests.Update(ctx, c); err != nil {
			return err
		}
		note := "Отправлено на проверку клуба"
		if from == string(coinvest.StatusRejected) {
			note = "Исправлено и повторно отправлено на проверку клуба"
		}
		if err := uc.coinvests.AddStatusHistory(ctx, &coinvest.StatusHistoryEntry{
			ID: uuid.New(), CoinvestID: c.ID, Status: c.Status, Note: note, CreatedAt: now,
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

func (uc *UseCase) requireDocuments(ctx context.Context, c *coinvest.CoinvestResale) error {
	reqTypes, err := uc.types.ListByLotType(ctx, c.LotType, true) // только обязательные (active)
	if err != nil {
		return err
	}
	if len(reqTypes) == 0 {
		return nil
	}
	files, err := uc.docs.ListByCoinvest(ctx, c.ID)
	if err != nil {
		return err
	}
	uploaded := make(map[uuid.UUID]struct{}, len(files))
	for _, f := range files {
		if f.RequiredDocumentTypeID != nil {
			uploaded[*f.RequiredDocumentTypeID] = struct{}{}
		}
	}
	var missing []string
	for _, t := range reqTypes {
		if _, ok := uploaded[t.ID]; !ok {
			missing = append(missing, t.Title)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	if len(missing) == 1 {
		return domain.Invalid(fmt.Sprintf("Загрузите обязательный документ: %s", missing[0]))
	}
	return domain.Invalid(fmt.Sprintf("Загрузите обязательные документы: %s", joinTitles(missing)))
}

func joinTitles(titles []string) string {
	if len(titles) == 0 {
		return ""
	}
	out := titles[0]
	for i := 1; i < len(titles); i++ {
		out += ", " + titles[i]
	}
	return out
}
