package register

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/audit"
	"github.com/soinvest/soinvest/backend/internal/domain/user"
	"github.com/soinvest/soinvest/backend/internal/ports/in"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
	"github.com/soinvest/soinvest/backend/internal/usecase/auditrec"
)

type UseCase struct {
	users  out.UserRepository
	hasher out.PasswordHasher
	clock  out.Clock
	audit  *auditrec.Recorder
}

func New(users out.UserRepository, hasher out.PasswordHasher, clock out.Clock, audit *auditrec.Recorder) *UseCase {
	return &UseCase{users: users, hasher: hasher, clock: clock, audit: audit}
}

func (uc *UseCase) Execute(ctx context.Context, input in.RegisterInput) (*in.RegisterResult, error) {
	email := strings.TrimSpace(strings.ToLower(input.Email))
	if email == "" || len(input.Password) < 6 {
		return nil, domain.Invalid("Укажите email и пароль не короче 6 символов")
	}
	if !input.Role.IsMemberRole() {
		return nil, domain.Invalid("Через форму можно зарегистрировать только организатора или инвестора")
	}

	var birth *time.Time
	if strings.TrimSpace(input.BirthDate) != "" {
		t, err := time.Parse("2006-01-02", strings.TrimSpace(input.BirthDate))
		if err != nil {
			return nil, domain.Invalid("Дата рождения должна быть в формате ГГГГ-ММ-ДД")
		}
		birth = &t
	}
	profile := user.ProfileInput{
		Name:        strings.TrimSpace(input.Name),
		Phone:       strings.TrimSpace(input.Phone),
		Telegram:    user.NormalizeTelegram(input.Telegram),
		BirthDate:   birth,
		CompanyName: strings.TrimSpace(input.CompanyName),
		About:       strings.TrimSpace(input.About),
	}
	if err := user.ValidateMemberProfile(input.Role, profile); err != nil {
		return nil, err
	}

	if _, err := uc.users.FindByEmail(ctx, email); err == nil {
		return nil, domain.ErrEmailTaken
	} else if err != domain.ErrNotFound {
		return nil, err
	}

	hash, err := uc.hasher.Hash(input.Password)
	if err != nil {
		return nil, err
	}
	now := uc.clock.Now().UTC().Truncate(time.Second)
	u := &user.User{
		ID:             uuid.New(),
		Email:          email,
		PasswordHash:   hash,
		Name:           profile.Name,
		Role:           input.Role,
		Roles:          []user.Role{input.Role},
		Phone:          profile.Phone,
		Telegram:       profile.Telegram,
		BirthDate:      profile.BirthDate,
		CompanyName:    profile.CompanyName,
		About:          profile.About,
		ApprovalStatus: user.ApprovalPending,
		CreatedAt:      now,
	}
	if err := uc.users.Create(ctx, u); err != nil {
		return nil, err
	}
	uc.audit.Write(ctx, audit.ActionRegister, audit.EntityUser, auditrec.ID(u.ID), true, map[string]any{
		"email": u.Email, "role": string(u.Role), "approval_status": string(u.ApprovalStatus),
	})
	return &in.RegisterResult{
		User:    u,
		Message: "Заявка отправлена. После проверки клубом вы сможете войти в систему.",
	}, nil
}
