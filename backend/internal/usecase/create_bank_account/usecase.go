package create_bank_account

import (
	"context"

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

func (uc *UseCase) Execute(ctx context.Context, input in.CreateBankAccountInput) (*bankaccount.BankAccount, error) {
	a, err := bankaccount.New(
		input.OrganizerID,
		input.Label, input.PayeeName, input.PayeeINN, input.PayeeKPP,
		input.BankName, input.BankBIC, input.BankAccount, input.BankCorrAccount,
		uc.clock.Now().UTC(),
	)
	if err != nil {
		return nil, err
	}
	if err := uc.accounts.Create(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}
