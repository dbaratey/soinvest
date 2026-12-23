package user

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
)

type Role string

const (
	RoleOrganizer Role = "organizer"
	RoleInvestor  Role = "investor"
	RoleClub      Role = "club"
	RoleAdmin     Role = "admin"
)

func (r Role) Valid() bool {
	switch r {
	case RoleOrganizer, RoleInvestor, RoleClub, RoleAdmin:
		return true
	default:
		return false
	}
}

func (r Role) IsMemberRole() bool {
	return r == RoleOrganizer || r == RoleInvestor
}

func (r Role) IsStaffRole() bool {
	return r == RoleClub || r == RoleAdmin
}

type ApprovalStatus string

const (
	ApprovalPending  ApprovalStatus = "pending"
	ApprovalApproved ApprovalStatus = "approved"
	ApprovalRejected ApprovalStatus = "rejected"
)

type User struct {
	ID             uuid.UUID
	Email          string
	PasswordHash   string
	Name           string
	Role           Role   // активная роль (для JWT / текущего интерфейса)
	Roles          []Role // все назначенные роли
	Phone          string
	Telegram       string
	BirthDate      *time.Time
	CompanyName    string
	About          string
	ApprovalStatus ApprovalStatus
	RejectionNote  string
	ReviewedAt     *time.Time
	CreatedAt      time.Time
}

func (u *User) HasRole(role Role) bool {
	for _, r := range u.Roles {
		if r == role {
			return true
		}
	}
	// fallback: legacy single-role rows before attach
	return len(u.Roles) == 0 && u.Role == role
}

func (u *User) HasStaffRole() bool {
	for _, r := range u.Roles {
		if r.IsStaffRole() {
			return true
		}
	}
	return len(u.Roles) == 0 && u.Role.IsStaffRole()
}

func (u *User) HasMemberRole() bool {
	for _, r := range u.Roles {
		if r.IsMemberRole() {
			return true
		}
	}
	return len(u.Roles) == 0 && u.Role.IsMemberRole()
}

// NormalizeRoles dedupes, validates and picks active role (must be in set).
func NormalizeRoles(roles []Role, active Role) ([]Role, Role, error) {
	seen := map[Role]struct{}{}
	var out []Role
	for _, r := range roles {
		if !r.Valid() {
			return nil, "", domain.Invalid("Некорректная роль")
		}
		if _, ok := seen[r]; ok {
			continue
		}
		seen[r] = struct{}{}
		out = append(out, r)
	}
	if len(out) == 0 {
		return nil, "", domain.Invalid("Укажите хотя бы одну роль")
	}
	order := []Role{RoleAdmin, RoleClub, RoleOrganizer, RoleInvestor}
	sorted := make([]Role, 0, len(out))
	for _, r := range order {
		if _, ok := seen[r]; ok {
			sorted = append(sorted, r)
		}
	}
	if active.Valid() {
		if _, ok := seen[active]; !ok {
			return nil, "", domain.Invalid("Активная роль должна быть среди назначенных")
		}
		return sorted, active, nil
	}
	return sorted, sorted[0], nil
}

func (u *User) SetRoles(roles []Role, active Role) error {
	normalized, act, err := NormalizeRoles(roles, active)
	if err != nil {
		return err
	}
	u.Roles = normalized
	u.Role = act
	return nil
}

func (u *User) SwitchRole(role Role) error {
	if !role.Valid() {
		return domain.Invalid("Некорректная роль")
	}
	if !u.HasRole(role) {
		return domain.Invalid("Эта роль вам не назначена")
	}
	u.Role = role
	return nil
}

type ProfileInput struct {
	Name        string
	Phone       string
	Telegram    string
	BirthDate   *time.Time
	CompanyName string
	About       string
}

func NormalizeTelegram(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "https://")
	s = strings.TrimPrefix(s, "http://")
	s = strings.TrimPrefix(s, "www.")
	if i := strings.Index(s, "t.me/"); i >= 0 {
		s = s[i+len("t.me/"):]
	} else if i := strings.Index(s, "telegram.me/"); i >= 0 {
		s = s[i+len("telegram.me/"):]
	}
	s = strings.TrimPrefix(s, "@")
	if i := strings.IndexAny(s, "/?#"); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}

func ValidateMemberProfile(role Role, in ProfileInput) error {
	if !role.IsMemberRole() {
		return domain.Invalid("Регистрация доступна только для организатора или инвестора")
	}
	if strings.TrimSpace(in.Name) == "" {
		return domain.Invalid("Укажите ФИО")
	}
	if strings.TrimSpace(in.Phone) == "" {
		return domain.Invalid("Укажите телефон")
	}
	if NormalizeTelegram(in.Telegram) == "" {
		return domain.Invalid("Укажите Telegram")
	}
	if in.BirthDate == nil {
		return domain.Invalid("Укажите дату рождения")
	}
	if in.BirthDate.After(time.Now().AddDate(-18, 0, 0)) {
		return domain.Invalid("Регистрация доступна с 18 лет")
	}
	if role == RoleOrganizer && strings.TrimSpace(in.About) == "" {
		return domain.Invalid("Организатору нужно кратко описать опыт")
	}
	return nil
}

func (u *User) CanLogin() error {
	switch u.ApprovalStatus {
	case ApprovalApproved:
		return nil
	case ApprovalPending:
		return domain.ErrPendingApproval
	case ApprovalRejected:
		return domain.ErrRejectedAccount
	default:
		return domain.ErrForbidden
	}
}

func (u *User) Approve(now time.Time) error {
	if u.HasStaffRole() {
		return domain.ErrInvalidInput
	}
	if u.ApprovalStatus != ApprovalPending {
		return domain.Invalid("Заявка уже рассмотрена")
	}
	u.ApprovalStatus = ApprovalApproved
	u.RejectionNote = ""
	u.ReviewedAt = &now
	return nil
}

func (u *User) Reject(note string, now time.Time) error {
	if u.HasStaffRole() {
		return domain.ErrInvalidInput
	}
	if u.ApprovalStatus != ApprovalPending {
		return domain.Invalid("Заявка уже рассмотрена")
	}
	if strings.TrimSpace(note) == "" {
		note = "Отклонено клубом"
	}
	u.ApprovalStatus = ApprovalRejected
	u.RejectionNote = strings.TrimSpace(note)
	u.ReviewedAt = &now
	return nil
}
