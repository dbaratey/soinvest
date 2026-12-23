package admin_update_user

import (
	"context"
	"strings"

	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/audit"
	"github.com/soinvest/soinvest/backend/internal/domain/user"
	"github.com/soinvest/soinvest/backend/internal/ports/in"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
	"github.com/soinvest/soinvest/backend/internal/usecase/admin_create_user"
	"github.com/soinvest/soinvest/backend/internal/usecase/auditrec"
)

type UseCase struct {
	users  out.UserRepository
	hasher out.PasswordHasher
	audit  *auditrec.Recorder
}

func New(users out.UserRepository, hasher out.PasswordHasher, audit *auditrec.Recorder) *UseCase {
	return &UseCase{users: users, hasher: hasher, audit: audit}
}

func (uc *UseCase) Execute(ctx context.Context, input in.AdminUpdateUserInput) (*user.User, error) {
	u, err := uc.users.FindByID(ctx, input.UserID)
	if err != nil {
		return nil, err
	}
	before := snapshotUser(u)

	email := strings.ToLower(strings.TrimSpace(input.Email))
	if email == "" {
		return nil, domain.Invalid("Укажите email")
	}
	roles := input.Roles
	if len(roles) == 0 && input.Role.Valid() {
		roles = []user.Role{input.Role}
	}
	roles, active, err := user.NormalizeRoles(roles, input.Role)
	if err != nil {
		return nil, err
	}
	if email != u.Email {
		if other, err := uc.users.FindByEmail(ctx, email); err == nil && other.ID != u.ID {
			return nil, domain.ErrEmailTaken
		} else if err != nil && err != domain.ErrNotFound {
			return nil, err
		}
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
	profile, err := admin_create_user.ParseProfile(profileRole, input.BirthDate, input.Name, input.Phone, input.Telegram, input.CompanyName, input.About)
	if err != nil {
		return nil, err
	}

	u.Email = email
	u.Name = profile.Name
	u.Role = active
	u.Roles = roles
	u.Phone = profile.Phone
	u.Telegram = profile.Telegram
	u.BirthDate = profile.BirthDate
	u.CompanyName = profile.CompanyName
	u.About = profile.About
	if input.ApprovalStatus != "" {
		u.ApprovalStatus = input.ApprovalStatus
	}
	passwordChanged := false
	if pw := strings.TrimSpace(input.Password); pw != "" {
		hash, err := uc.hasher.Hash(pw)
		if err != nil {
			return nil, err
		}
		u.PasswordHash = hash
		passwordChanged = true
	}
	if err := uc.users.Update(ctx, u); err != nil {
		return nil, err
	}
	meta := map[string]any{
		"before": before,
		"after":  snapshotUser(u),
	}
	if passwordChanged {
		meta["password_changed"] = true
	}
	uc.audit.Write(ctx, audit.ActionUserUpdate, audit.EntityUser, auditrec.ID(u.ID), true, meta)
	return u, nil
}

func snapshotUser(u *user.User) map[string]any {
	roles := make([]string, 0, len(u.Roles))
	for _, r := range u.Roles {
		roles = append(roles, string(r))
	}
	m := map[string]any{
		"email": u.Email, "name": u.Name, "role": string(u.Role), "roles": roles,
		"phone": u.Phone, "telegram": u.Telegram,
		"company_name": u.CompanyName, "about": u.About,
		"approval_status": string(u.ApprovalStatus),
	}
	if u.BirthDate != nil {
		m["birth_date"] = u.BirthDate.Format("2006-01-02")
	}
	return m
}
