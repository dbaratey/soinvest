package update_bank_account

import (
	"context"

	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/bankaccount"
	"github.com/soinvest/soinvest/backend/internal/ports/in"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
)

type UseCase struct {
	accounts out.BankAccountRepository
	clock    out.Clock
}

func New(accounts out.BankAccountRepository, clock out.Clock) *UseCase {
	return &UseCase{accounts: accounts, clock: clock}
}

func (uc *UseCase) Execute(ctx context.Context, input in.UpdateBankAccountInput) (*bankaccount.BankAccount, error) {
	a, err := uc.accounts.FindByID(ctx, input.AccountID)
	if err != nil {
		return nil, err
	}
	if !input.AsAdmin && a.OrganizerID != input.OrganizerID {
		return nil, domain.ErrForbidden
	}
	if err := a.Update(
		input.Label, input.PayeeName, input.PayeeINN, input.PayeeKPP,
		input.BankName, input.BankBIC, input.BankAccount, input.BankCorrAccount,
		uc.clock.Now().UTC(),
	); err != nil {
		return nil, err
	}
	if err := uc.accounts.Update(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}
