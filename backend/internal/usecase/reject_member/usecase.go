package reject_member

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

func (uc *UseCase) Execute(ctx context.Context, userID uuid.UUID, note string) (*user.User, error) {
	u, err := uc.users.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	from := string(u.ApprovalStatus)
	now := uc.clock.Now().UTC()
	if err := u.Reject(note, now); err != nil {
		return nil, err
	}
	if err := uc.users.Update(ctx, u); err != nil {
		return nil, err
	}
	uc.audit.Status(ctx, audit.ActionUserReject, audit.EntityUser, u.ID, from, string(u.ApprovalStatus), map[string]any{
		"email": u.Email, "role": string(u.Role), "note": u.RejectionNote,
	})
	return u, nil
}
