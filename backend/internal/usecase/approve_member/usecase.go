package approve_member

import (
	"context"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain/audit"
	"github.com/soinvest/soinvest/backend/internal/domain/user"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
	"github.com/soinvest/soinvest/backend/internal/usecase/auditrec"
)

type UseCase struct {
	users out.UserRepository
	clock out.Clock
	audit *auditrec.Recorder
}

func New(users out.UserRepository, clock out.Clock, audit *auditrec.Recorder) *UseCase {
	return &UseCase{users: users, clock: clock, audit: audit}
}

func (uc *UseCase) Execute(ctx context.Context, userID uuid.UUID) (*user.User, error) {
	u, err := uc.users.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	from := string(u.ApprovalStatus)
	now := uc.clock.Now().UTC()
	if err := u.Approve(now); err != nil {
		return nil, err
	}
	if err := uc.users.Update(ctx, u); err != nil {
		return nil, err
	}
	uc.audit.Status(ctx, audit.ActionUserApprove, audit.EntityUser, u.ID, from, string(u.ApprovalStatus), map[string]any{
		"email": u.Email, "role": string(u.Role),
	})
	return u, nil
}
