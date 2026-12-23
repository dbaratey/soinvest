package postgres

import (
	"context"
	"database/sql"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/adapters/auth"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/user"
)

func SeedUsers(ctx context.Context, db *sql.DB, hasher *auth.BcryptHasher, log *slog.Logger) error {
	birth := time.Date(1990, 5, 15, 0, 0, 0, 0, time.UTC)
	seeds := []struct {
		email, password, name, phone, telegram, company, about string
		role                                                    user.Role
	}{
		{
			"organizer@soinvest.local", "password", "Демо Организатор",
			"", "", "Демо Компания",
			"Вымышленный участник для локальной демонстрации", user.RoleOrganizer,
		},
		{
			"investor@soinvest.local", "password", "Демо Инвестор",
			"", "", "",
			"", user.RoleInvestor,
		},
		{
			"club@soinvest.local", "password", "Клуб Демо",
			"", "", "", "", user.RoleClub,
		},
		{
			"admin@soinvest.local", "password", "Администратор",
			"", "", "", "", user.RoleAdmin,
		},
	}
	repo := NewUserRepo(db)
	for _, s := range seeds {
		_, err := repo.FindByEmail(ctx, s.email)
		if err == nil {
			continue
		}
		if err != domain.ErrNotFound {
			return err
		}
		hash, err := hasher.Hash(s.password)
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		u := &user.User{
			ID:             uuid.New(),
			Email:          s.email,
			PasswordHash:   hash,
			Name:           s.name,
			Role:           s.role,
			Phone:          s.phone,
			Telegram:       s.telegram,
			CompanyName:    s.company,
			About:          s.about,
			ApprovalStatus: user.ApprovalApproved,
			CreatedAt:      now,
			ReviewedAt:     &now,
		}
		if s.role.IsMemberRole() {
			b := birth
			u.BirthDate = &b
		}
		if err := repo.Create(ctx, u); err != nil {
			return err
		}
		log.Info("seeded user", "email", s.email, "role", s.role)
	}
	return nil
}
