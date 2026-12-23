package admin_delete_required_document_type

import (
	"context"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
)

type UseCase struct {
	types out.RequiredDocumentTypeRepository
	docs  out.DocumentRepository
	tx    out.TxManager
}

func New(types out.RequiredDocumentTypeRepository, docs out.DocumentRepository, tx out.TxManager) *UseCase {
	return &UseCase{types: types, docs: docs, tx: tx}
}

func (uc *UseCase) Execute(ctx context.Context, id uuid.UUID) error {
	return uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		t, err := uc.types.FindByID(ctx, id)
		if err != nil {
			return err
		}
		// Уже загруженные файлы остаются как дополнительные вложения.
		if err := uc.docs.DetachType(ctx, id, t.Title); err != nil {
			return err
		}
		return uc.types.Delete(ctx, id)
	})
}
