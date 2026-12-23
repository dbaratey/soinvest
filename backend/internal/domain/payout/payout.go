package payout

import (
	"time"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
)

type Status string

const (
	StatusPending         Status = "pending"
	StatusAwaitingReceipt Status = "awaiting_receipt"
	StatusPaid            Status = "paid"
)

type Role string

const (
	RoleInvestor  Role = "investor"
	RoleOrganizer Role = "organizer"
	RoleClub      Role = "club"
)

type Payout struct {
	ID          uuid.UUID
	CoinvestID  uuid.UUID
	UserID      uuid.UUID
	Role        Role
	Principal   int64
	ProfitShare int64
	Total       int64
	Status      Status
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func New(coinvestID, userID uuid.UUID, role Role, principal, profitShare int64, now time.Time) (*Payout, error) {
	total := principal + profitShare
	if total < 0 {
		return nil, domain.ErrInvalidInput
	}
	return &Payout{
		ID:          uuid.New(),
		CoinvestID:  coinvestID,
		UserID:      userID,
		Role:        role,
		Principal:   principal,
		ProfitShare: profitShare,
		Total:       total,
		Status:      StatusPending,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

// MarkSent: организатор отметил, что перевод отправлен.
// Для доли организатора сразу paid (самому себе подтверждать незачем).
func (p *Payout) MarkSent(now time.Time) error {
	if p.Status != StatusPending {
		return domain.ErrInvalidTransition
	}
	if p.Role == RoleOrganizer {
		p.Status = StatusPaid
	} else {
		// инвестор и клуб подтверждают получение
		p.Status = StatusAwaitingReceipt
	}
	p.UpdatedAt = now
	return nil
}

// ConfirmReceipt: получатель подтвердил получение денег.
func (p *Payout) ConfirmReceipt(now time.Time) error {
	if p.Status != StatusAwaitingReceipt {
		return domain.ErrInvalidTransition
	}
	p.Status = StatusPaid
	p.UpdatedAt = now
	return nil
}
