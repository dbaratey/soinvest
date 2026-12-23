package login

import (
	"context"
	"errors"
	"strings"

	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/audit"
	"github.com/soinvest/soinvest/backend/internal/platform/actorctx"
	"github.com/soinvest/soinvest/backend/internal/ports/in"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
	"github.com/soinvest/soinvest/backend/internal/usecase/auditrec"
)

type UseCase struct {
	users  out.UserRepository
	hasher out.PasswordHasher
	tokens out.TokenService
	audit  *auditrec.Recorder
}

func New(users out.UserRepository, hasher out.PasswordHasher, tokens out.TokenService, audit *auditrec.Recorder) *UseCase {
	return &UseCase{users: users, hasher: hasher, tokens: tokens, audit: audit}
}

func (uc *UseCase) Execute(ctx context.Context, input in.LoginInput) (*in.AuthResult, error) {
	email := strings.TrimSpace(strings.ToLower(input.Email))
	if email == "" || input.Password == "" {
		return nil, domain.Invalid("Укажите email и пароль")
	}
	u, err := uc.users.FindByEmail(ctx, email)
	if err != nil {
		if err == domain.ErrNotFound {
			uc.audit.Write(ctx, audit.ActionLoginFailure, audit.EntityUser, nil, false, map[string]any{
				"email": email, "reason": "invalid_credentials",
			})
			return nil, domain.ErrInvalidCredentials
		}
		return nil, err
	}
	if err := uc.hasher.Compare(u.PasswordHash, input.Password); err != nil {
		uc.audit.Write(ctx, audit.ActionLoginFailure, audit.EntityUser, auditrec.ID(u.ID), false, map[string]any{
			"email": email, "reason": "invalid_credentials",
		})
		return nil, domain.ErrInvalidCredentials
	}
	if err := u.CanLogin(); err != nil {
		reason := "denied"
		if errors.Is(err, domain.ErrPendingApproval) {
			reason = "pending"
		} else if errors.Is(err, domain.ErrRejectedAccount) {
			reason = "rejected"
		}
		uc.audit.Write(ctx, audit.ActionLoginDenied, audit.EntityUser, auditrec.ID(u.ID), false, map[string]any{
			"email": email, "approval_status": string(u.ApprovalStatus), "reason": reason,
		})
		return nil, err
	}
	token, err := uc.tokens.Issue(u.ID, u.Role, u.Email)
	if err != nil {
		return nil, err
	}
	uc.audit.Write(actorctx.With(ctx, u.ID, u.Role), audit.ActionLoginSuccess, audit.EntityUser, auditrec.ID(u.ID), true, map[string]any{
		"email": email, "role": string(u.Role),
	})
	return &in.AuthResult{Token: token, User: u}, nil
}
