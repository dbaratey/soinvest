package bankaccount

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
)

type BankAccount struct {
	ID              uuid.UUID
	OrganizerID     uuid.UUID
	Label           string
	PayeeName       string
	PayeeINN        string
	PayeeKPP        string
	BankName        string
	BankBIC         string
	BankAccount     string
	BankCorrAccount string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (a *BankAccount) PaymentDetails() coinvest.PaymentDetails {
	return coinvest.PaymentDetails{
		PayeeName:       a.PayeeName,
		PayeeINN:        a.PayeeINN,
		PayeeKPP:        a.PayeeKPP,
		BankName:        a.BankName,
		BankBIC:         a.BankBIC,
		BankAccount:     a.BankAccount,
		BankCorrAccount: a.BankCorrAccount,
	}
}

func New(
	organizerID uuid.UUID,
	label, payeeName, payeeINN, payeeKPP, bankName, bankBIC, bankAccount, bankCorrAccount string,
	now time.Time,
) (*BankAccount, error) {
	if organizerID == uuid.Nil {
		return nil, domain.Invalid("Укажите организатора")
	}
	pay, err := coinvest.ParsePaymentDetails(payeeName, payeeINN, payeeKPP, bankName, bankBIC, bankAccount, bankCorrAccount, true)
	if err != nil {
		return nil, err
	}
	label = strings.TrimSpace(label)
	if label == "" {
		label = defaultLabel(pay)
	}
	return &BankAccount{
		ID:              uuid.New(),
		OrganizerID:     organizerID,
		Label:           label,
		PayeeName:       pay.PayeeName,
		PayeeINN:        pay.PayeeINN,
		PayeeKPP:        pay.PayeeKPP,
		BankName:        pay.BankName,
		BankBIC:         pay.BankBIC,
		BankAccount:     pay.BankAccount,
		BankCorrAccount: pay.BankCorrAccount,
		CreatedAt:       now,
		UpdatedAt:       now,
	}, nil
}

func (a *BankAccount) Update(
	label, payeeName, payeeINN, payeeKPP, bankName, bankBIC, bankAccount, bankCorrAccount string,
	now time.Time,
) error {
	pay, err := coinvest.ParsePaymentDetails(payeeName, payeeINN, payeeKPP, bankName, bankBIC, bankAccount, bankCorrAccount, true)
	if err != nil {
		return err
	}
	label = strings.TrimSpace(label)
	if label == "" {
		label = defaultLabel(pay)
	}
	a.Label = label
	a.PayeeName = pay.PayeeName
	a.PayeeINN = pay.PayeeINN
	a.PayeeKPP = pay.PayeeKPP
	a.BankName = pay.BankName
	a.BankBIC = pay.BankBIC
	a.BankAccount = pay.BankAccount
	a.BankCorrAccount = pay.BankCorrAccount
	a.UpdatedAt = now
	return nil
}

func defaultLabel(pay coinvest.PaymentDetails) string {
	acc := pay.BankAccount
	suffix := acc
	if len(acc) >= 4 {
		suffix = acc[len(acc)-4:]
	}
	bank := pay.BankName
	if bank == "" {
		bank = "Счёт"
	}
	return bank + " …" + suffix
}
