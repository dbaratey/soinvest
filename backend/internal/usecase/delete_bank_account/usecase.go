package delete_bank_account

import (
	"context"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
)

type UseCase struct {
	accounts out.BankAccountRepository
}

func New(accounts out.BankAccountRepository) *UseCase {
	return &UseCase{accounts: accounts}
}

func (uc *UseCase) Execute(ctx context.Context, accountID, organizerID uuid.UUID, asAdmin bool) error {
	a, err := uc.accounts.FindByID(ctx, accountID)
	if err != nil {
		return err
	}
	if !asAdmin && a.OrganizerID != organizerID {
		return domain.ErrForbidden
	}
	return uc.accounts.Delete(ctx, accountID)
}
