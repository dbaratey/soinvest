package contribution

import (
	"time"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
)

type Status string

const (
	StatusPending               Status = "pending"
	StatusConfirmed             Status = "confirmed"
	StatusRejected              Status = "rejected"
	StatusRefundPending         Status = "refund_pending"          // организатор должен вернуть ДС
	StatusAwaitingRefundReceipt Status = "awaiting_refund_receipt" // возврат отправлен, ждём инвестора
	StatusRefunded              Status = "refunded"
)

type Contribution struct {
	ID            uuid.UUID
	CoinvestID    uuid.UUID
	InvestorID    uuid.UUID
	Amount        int64 // полная сумма заявки
	DepositAmount int64 // сколько перевести на этапе задатка
	RemainderPaid bool
	Status        Status
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// DepositAmountOf — доля задатка от заявки (bps от 10% до 100%).
func DepositAmountOf(amount int64, depositShareBps int) int64 {
	if amount <= 0 {
		return 0
	}
	bps := depositShareBps
	if bps < 1000 {
		bps = 1000
	}
	if bps > 10000 {
		bps = 10000
	}
	d := amount * int64(bps) / 10000
	if d < 1 {
		d = 1
	}
	if d > amount {
		return amount
	}
	return d
}

func New(coinvestID, investorID uuid.UUID, amount int64, depositShareBps int, now time.Time) (*Contribution, error) {
	if amount <= 0 {
		return nil, domain.ErrInvalidInput
	}
	dep := DepositAmountOf(amount, depositShareBps)
	return &Contribution{
		ID:            uuid.New(),
		CoinvestID:    coinvestID,
		InvestorID:    investorID,
		Amount:        amount,
		DepositAmount: dep,
		RemainderPaid: dep >= amount,
		Status:        StatusPending,
		CreatedAt:     now,
		UpdatedAt:     now,
	}, nil
}

func (c *Contribution) RemainderDue() int64 {
	rem := c.Amount - c.DepositAmount
	if rem < 0 {
		return 0
	}
	return rem
}

// PaidAmount — сколько инвестор уже перевёл (задаток или полную заявку).
func (c *Contribution) PaidAmount() int64 {
	if c.Status == StatusPending || c.Status == StatusRejected {
		return 0
	}
	if c.RemainderPaid {
		return c.Amount
	}
	return c.DepositAmount
}

func (c *Contribution) Confirm(now time.Time) error {
	if c.Status != StatusPending {
		return domain.ErrInvalidTransition
	}
	c.Status = StatusConfirmed
	c.UpdatedAt = now
	return nil
}

func (c *Contribution) Reject(now time.Time) error {
	if c.Status != StatusPending {
		return domain.ErrInvalidTransition
	}
	c.Status = StatusRejected
	c.UpdatedAt = now
	return nil
}

func (c *Contribution) MarkRefundPending(now time.Time) error {
	if c.Status != StatusConfirmed {
		return domain.ErrInvalidTransition
	}
	c.Status = StatusRefundPending
	c.UpdatedAt = now
	return nil
}

// MarkRefundSent: организатор отметил, что вернул вложенные ДС инвестору.
func (c *Contribution) MarkRefundSent(now time.Time) error {
	if c.Status != StatusRefundPending {
		return domain.ErrInvalidTransition
	}
	c.Status = StatusAwaitingRefundReceipt
	c.UpdatedAt = now
	return nil
}

// ConfirmRefund: инвестор подтвердил получение возврата.
func (c *Contribution) ConfirmRefund(now time.Time) error {
	if c.Status != StatusAwaitingRefundReceipt {
		return domain.ErrInvalidTransition
	}
	c.Status = StatusRefunded
	c.UpdatedAt = now
	return nil
}

func (c *Contribution) ConfirmRemainder(now time.Time) error {
	if c.Status != StatusConfirmed {
		return domain.ErrInvalidTransition
	}
	if c.RemainderPaid || c.RemainderDue() <= 0 {
		return domain.ErrInvalidTransition
	}
	c.RemainderPaid = true
	c.UpdatedAt = now
	return nil
}
