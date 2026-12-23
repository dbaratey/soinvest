package suggest_banks

import (
	"context"
	"strings"

	"github.com/soinvest/soinvest/backend/internal/ports/out"
)

type UseCase struct {
	banks out.BankSuggest
}

func New(banks out.BankSuggest) *UseCase {
	return &UseCase{banks: banks}
}

func (uc *UseCase) Execute(ctx context.Context, query string) ([]out.BankSuggestion, error) {
	return uc.banks.Suggest(ctx, strings.TrimSpace(query))
}
