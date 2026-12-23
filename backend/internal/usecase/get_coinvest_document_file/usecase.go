package get_coinvest_document_file

import (
	"context"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/user"
	"github.com/soinvest/soinvest/backend/internal/ports/in"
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

func (uc *UseCase) Execute(ctx context.Context, coinvestID, documentID, actorID uuid.UUID, role user.Role) (*in.DocumentFileResult, error) {
	c, err := uc.coinvests.FindByID(ctx, coinvestID)
	if err != nil {
		return nil, err
	}
	if c.OrganizerID != actorID && !role.IsStaffRole() {
		return nil, domain.ErrForbidden
	}
	f, err := uc.docs.FindByID(ctx, documentID)
	if err != nil {
		return nil, err
	}
	if f.CoinvestID != coinvestID {
		return nil, domain.ErrNotFound
	}
	r, err := uc.storage.Open(f.StorageKey)
	if err != nil {
		return nil, err
	}
	return &in.DocumentFileResult{File: f, Reader: r}, nil
}
