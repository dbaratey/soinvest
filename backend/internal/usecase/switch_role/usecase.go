package switch_role

import (
	"context"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain/user"
	"github.com/soinvest/soinvest/backend/internal/ports/in"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
)

type UseCase struct {
	users  out.UserRepository
	tokens out.TokenService
}

func New(users out.UserRepository, tokens out.TokenService) *UseCase {
	return &UseCase{users: users, tokens: tokens}
}

func (uc *UseCase) Execute(ctx context.Context, userID uuid.UUID, role user.Role) (*in.AuthResult, error) {
	u, err := uc.users.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if err := u.CanLogin(); err != nil {
		return nil, err
	}
	if err := u.SwitchRole(role); err != nil {
		return nil, err
	}
	if err := uc.users.Update(ctx, u); err != nil {
		return nil, err
	}
	token, err := uc.tokens.Issue(u.ID, u.Role, u.Email)
	if err != nil {
		return nil, err
	}
	return &in.AuthResult{Token: token, User: u}, nil
}
