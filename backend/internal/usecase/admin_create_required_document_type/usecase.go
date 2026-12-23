package admin_create_required_document_type

import (
	"context"

	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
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

func (uc *UseCase) Execute(ctx context.Context, input in.AdminCreateRequiredDocumentTypeInput) (*document.RequiredType, error) {
	lt, err := coinvest.ParseLotType(input.LotType)
	if err != nil {
		return nil, err
	}
	t, err := document.NewRequiredType(lt, input.Code, input.Title, input.SortOrder, uc.clock.Now().UTC())
	if err != nil {
		return nil, err
	}
	if err := uc.types.Create(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}
