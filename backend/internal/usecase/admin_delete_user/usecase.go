package admin_delete_user

import (
	"context"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain/audit"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
	"github.com/soinvest/soinvest/backend/internal/usecase/auditrec"
)

type UseCase struct {
	users out.UserRepository
	audit *auditrec.Recorder
}

func New(users out.UserRepository, audit *auditrec.Recorder) *UseCase {
	return &UseCase{users: users, audit: audit}
}

func (uc *UseCase) Execute(ctx context.Context, userID uuid.UUID) error {
	u, err := uc.users.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	meta := map[string]any{
		"email": u.Email, "name": u.Name, "role": string(u.Role),
		"approval_status": string(u.ApprovalStatus),
	}
	if err := uc.users.Delete(ctx, userID); err != nil {
		return err
	}
	uc.audit.Write(ctx, audit.ActionUserDelete, audit.EntityUser, auditrec.ID(userID), true, meta)
	return nil
}
