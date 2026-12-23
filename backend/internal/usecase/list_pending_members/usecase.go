package list_pending_members

import (
	"context"

	"github.com/soinvest/soinvest/backend/internal/domain/user"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
)

type UseCase struct {
	users out.UserRepository
}

func New(users out.UserRepository) *UseCase {
	return &UseCase{users: users}
}

func (uc *UseCase) Execute(ctx context.Context) ([]*user.User, error) {
	return uc.users.ListByApprovalStatus(ctx, user.ApprovalPending)
}
