package resolve_payment

import (
	"context"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/bankaccount"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
	"github.com/soinvest/soinvest/backend/internal/ports/in"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
)

// Account resolves payment_account_id or creates a new account for the organizer.
func Account(
	ctx context.Context,
	accounts out.BankAccountRepository,
	clock out.Clock,
	organizerID uuid.UUID,
	accountID uuid.UUID,
	newAcc *in.PaymentAccountInput,
) (uuid.UUID, coinvest.PaymentDetails, error) {
	if newAcc != nil {
		a, err := bankaccount.New(
			organizerID,
			newAcc.Label, newAcc.PayeeName, newAcc.PayeeINN, newAcc.PayeeKPP,
			newAcc.BankName, newAcc.BankBIC, newAcc.BankAccount, newAcc.BankCorrAccount,
			clock.Now().UTC(),
		)
		if err != nil {
			return uuid.Nil, coinvest.PaymentDetails{}, err
		}
		if err := accounts.Create(ctx, a); err != nil {
			return uuid.Nil, coinvest.PaymentDetails{}, err
		}
		return a.ID, a.PaymentDetails(), nil
	}
	if accountID == uuid.Nil {
		return uuid.Nil, coinvest.PaymentDetails{}, domain.Invalid("Выберите счёт для сбора средств")
	}
	a, err := accounts.FindByID(ctx, accountID)
	if err != nil {
		return uuid.Nil, coinvest.PaymentDetails{}, err
	}
	if a.OrganizerID != organizerID {
		return uuid.Nil, coinvest.PaymentDetails{}, domain.Invalid("Счёт не принадлежит организатору лота")
	}
	return a.ID, a.PaymentDetails(), nil
}
