package delete_coinvest_document

import (
	"context"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
)

type UseCase struct {
	coinvests out.CoinvestRepository
	docs      out.DocumentRepository
	storage   out.FileStorage
}

func New(coinvests out.CoinvestRepository, docs out.DocumentRepository, storage out.FileStorage) *UseCase {
	return &UseCase{coinvests: coinvests, docs: docs, storage: storage}
}

func (uc *UseCase) Execute(ctx context.Context, coinvestID, documentID, organizerID uuid.UUID) error {
	c, err := uc.coinvests.FindByID(ctx, coinvestID)
	if err != nil {
		return err
	}
	if c.OrganizerID != organizerID {
		return domain.ErrForbidden
	}
	if c.Status != coinvest.StatusObjectFound && c.Status != coinvest.StatusRejected {
		return domain.ErrInvalidTransition
	}
	f, err := uc.docs.FindByID(ctx, documentID)
	if err != nil {
		return err
	}
	if f.CoinvestID != coinvestID {
		return domain.ErrNotFound
	}
	if err := uc.docs.Delete(ctx, documentID); err != nil {
		return err
	}
	_ = uc.storage.Delete(f.StorageKey)
	return nil
}
