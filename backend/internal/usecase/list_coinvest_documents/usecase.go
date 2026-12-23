package list_coinvest_documents

import (
	"context"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/document"
	"github.com/soinvest/soinvest/backend/internal/domain/user"
	"github.com/soinvest/soinvest/backend/internal/ports/in"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
)

type UseCase struct {
	coinvests out.CoinvestRepository
	types     out.RequiredDocumentTypeRepository
	docs      out.DocumentRepository
}

func New(coinvests out.CoinvestRepository, types out.RequiredDocumentTypeRepository, docs out.DocumentRepository) *UseCase {
	return &UseCase{coinvests: coinvests, types: types, docs: docs}
}

func (uc *UseCase) Execute(ctx context.Context, coinvestID, actorID uuid.UUID, role user.Role) (*in.DocumentChecklist, error) {
	c, err := uc.coinvests.FindByID(ctx, coinvestID)
	if err != nil {
		return nil, err
	}
	if c.OrganizerID != actorID && !role.IsStaffRole() {
		return nil, domain.ErrForbidden
	}
	// Все настроенные типы (и обязательные, и необязательные)
	reqTypes, err := uc.types.ListByLotType(ctx, c.LotType, false)
	if err != nil {
		return nil, err
	}
	files, err := uc.docs.ListByCoinvest(ctx, coinvestID)
	if err != nil {
		return nil, err
	}
	byType := make(map[uuid.UUID][]*document.File)
	var extra []*document.File
	for _, f := range files {
		if f.RequiredDocumentTypeID == nil {
			extra = append(extra, f)
			continue
		}
		byType[*f.RequiredDocumentTypeID] = append(byType[*f.RequiredDocumentTypeID], f)
	}
	items := make([]*in.DocumentChecklistItem, 0, len(reqTypes))
	for _, t := range reqTypes {
		docs := byType[t.ID]
		if docs == nil {
			docs = []*document.File{}
		}
		items = append(items, &in.DocumentChecklistItem{
			Type:      t,
			Documents: docs,
		})
	}
	if extra == nil {
		extra = []*document.File{}
	}
	return &in.DocumentChecklist{Items: items, Extra: extra}, nil
}
