package list_bank_accounts

import (
	"context"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain/bankaccount"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
)

type UseCase struct {
	accounts out.BankAccountRepository
}

func New(accounts out.BankAccountRepository) *UseCase {
	return &UseCase{accounts: accounts}
}

func (uc *UseCase) Execute(ctx context.Context, organizerID uuid.UUID) ([]*bankaccount.BankAccount, error) {
	return uc.accounts.ListByOrganizer(ctx, organizerID)
}
