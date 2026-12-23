package admin_update_required_document_type

import (
	"context"

	"github.com/soinvest/soinvest/backend/internal/domain/document"
	"github.com/soinvest/soinvest/backend/internal/ports/in"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
)

type UseCase struct {
	types out.RequiredDocumentTypeRepository
	clock out.Clock
}

func New(types out.RequiredDocumentTypeRepository, clock out.Clock) *UseCase {
	return &UseCase{types: types, clock: clock}
}

func (uc *UseCase) Execute(ctx context.Context, input in.AdminUpdateRequiredDocumentTypeInput) (*document.RequiredType, error) {
	t, err := uc.types.FindByID(ctx, input.ID)
	if err != nil {
		return nil, err
	}
	if err := t.ApplyAdminUpdate(input.Title, input.SortOrder, input.Active, uc.clock.Now().UTC()); err != nil {
		return nil, err
	}
	if err := uc.types.Update(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}
