package list_required_document_types

import (
	"context"
	"strings"

	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
	"github.com/soinvest/soinvest/backend/internal/domain/document"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
)

type UseCase struct {
	types out.RequiredDocumentTypeRepository
}

func New(types out.RequiredDocumentTypeRepository) *UseCase {
	return &UseCase{types: types}
}

func (uc *UseCase) Execute(ctx context.Context, lotType string, activeOnly bool) ([]*document.RequiredType, error) {
	lotType = strings.TrimSpace(lotType)
	if lotType == "" {
		if activeOnly {
			// Public organizer list always requires lot_type.
			return nil, domain.Invalid("Укажите тип лота")
		}
		return uc.types.ListAll(ctx)
	}
	lt, err := coinvest.ParseLotType(lotType)
	if err != nil {
		return nil, err
	}
	return uc.types.ListByLotType(ctx, lt, activeOnly)
}
