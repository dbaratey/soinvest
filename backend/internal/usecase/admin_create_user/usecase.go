package admin_create_user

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

func (uc *UseCase) Execute(ctx context.Context, input in.AdminCreateUserInput) (*user.User, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))
	if email == "" || strings.TrimSpace(input.Password) == "" {
		return nil, domain.Invalid("Укажите email и пароль")
	}
	if strings.TrimSpace(input.Name) == "" {
		return nil, domain.Invalid("Укажите имя")
	}
	roles := input.Roles
	if len(roles) == 0 && input.Role.Valid() {
		roles = []user.Role{input.Role}
	}
	roles, active, err := user.NormalizeRoles(roles, input.Role)
	if err != nil {
		return nil, err
	}
	if _, err := uc.users.FindByEmail(ctx, email); err == nil {
		return nil, domain.ErrEmailTaken
	} else if err != domain.ErrNotFound {
		return nil, err
	}

	profileRole := active
	for _, r := range roles {
		if r == user.RoleOrganizer {
			profileRole = user.RoleOrganizer
			break
		}
		if r.IsMemberRole() {
			profileRole = r
		}
	}
	profile, err := ParseProfile(profileRole, input.BirthDate, input.Name, input.Phone, input.Telegram, input.CompanyName, input.About)
	if err != nil {
		return nil, err
	}

	hash, err := uc.hasher.Hash(input.Password)
	if err != nil {
		return nil, err
	}
	now := uc.clock.Now().UTC()
	status := input.ApprovalStatus
	if status == "" {
		status = user.ApprovalApproved
	}
	u := &user.User{
		ID:             uuid.New(),
		Email:          email,
		PasswordHash:   hash,
		Name:           profile.Name,
		Role:           active,
		Roles:          roles,
		Phone:          profile.Phone,
		Telegram:       profile.Telegram,
		BirthDate:      profile.BirthDate,
		CompanyName:    profile.CompanyName,
		About:          profile.About,
		ApprovalStatus: status,
		CreatedAt:      now,
		ReviewedAt:     &now,
	}
	if err := uc.users.Create(ctx, u); err != nil {
		return nil, err
	}
	uc.audit.Write(ctx, audit.ActionUserCreate, audit.EntityUser, auditrec.ID(u.ID), true, map[string]any{
		"email": u.Email, "name": u.Name, "role": string(u.Role), "roles": rolesStrings(u.Roles),
		"approval_status": string(u.ApprovalStatus),
	})
	return u, nil
}

func rolesStrings(roles []user.Role) []string {
	out := make([]string, 0, len(roles))
	for _, r := range roles {
		out = append(out, string(r))
	}
	return out
}

func ParseProfile(role user.Role, birth, name, phone, telegram, company, about string) (user.ProfileInput, error) {
	in := user.ProfileInput{
		Name: strings.TrimSpace(name), Phone: strings.TrimSpace(phone),
		Telegram:    user.NormalizeTelegram(telegram),
		CompanyName: strings.TrimSpace(company), About: strings.TrimSpace(about),
	}
	if birth = strings.TrimSpace(birth); birth != "" {
		t, err := time.Parse("2006-01-02", birth)
		if err != nil {
			return in, domain.Invalid("Дата рождения: ГГГГ-ММ-ДД")
		}
		in.BirthDate = &t
	}
	if role.IsMemberRole() {
		if err := user.ValidateMemberProfile(role, in); err != nil {
			return in, err
		}
	}
	return in, nil
}
