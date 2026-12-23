package admin_update_coinvest

import (
	"context"
	"strings"
	"time"

	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
	"github.com/soinvest/soinvest/backend/internal/domain/user"
	"github.com/soinvest/soinvest/backend/internal/ports/in"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
	"github.com/soinvest/soinvest/backend/internal/usecase/resolve_payment"
)

type UseCase struct {
	coinvests out.CoinvestRepository
	accounts  out.BankAccountRepository
	users     out.UserRepository
	tx        out.TxManager
	clock     out.Clock
}

func New(coinvests out.CoinvestRepository, accounts out.BankAccountRepository, users out.UserRepository, tx out.TxManager, clock out.Clock) *UseCase {
	return &UseCase{coinvests: coinvests, accounts: accounts, users: users, tx: tx, clock: clock}
}

func (uc *UseCase) Execute(ctx context.Context, input in.AdminUpdateCoinvestInput) (*coinvest.CoinvestResale, error) {
	org, err := uc.users.FindByID(ctx, input.OrganizerID)
	if err != nil {
		return nil, err
	}
	if !org.HasRole(user.RoleOrganizer) {
		return nil, domain.Invalid("Организатор лота должен иметь роль organizer")
	}
	saleAt, err := time.Parse("2006-01-02", strings.TrimSpace(input.ExpectedSaleAt))
	if err != nil {
		return nil, domain.Invalid("Укажите предполагаемый срок продажи (ГГГГ-ММ-ДД)")
	}
	fundEnds, err := time.Parse("2006-01-02", strings.TrimSpace(input.FundingEndsAt))
	if err != nil {
		return nil, domain.Invalid("Укажите дату окончания сбора средств (ГГГГ-ММ-ДД)")
	}
	auctionAt, err := time.Parse("2006-01-02", strings.TrimSpace(input.AuctionAt))
	if err != nil {
		return nil, domain.Invalid("Укажите дату торгов (ГГГГ-ММ-ДД)")
	}
	taxMode, err := coinvest.ParseTaxMode(input.TaxMode)
	if err != nil {
		return nil, err
	}
	lotType, err := coinvest.ParseLotType(input.LotType)
	if err != nil {
		return nil, err
	}
	now := uc.clock.Now().UTC()
	var result *coinvest.CoinvestResale
	err = uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		c, err := uc.coinvests.FindByIDForUpdate(ctx, input.CoinvestID)
		if err != nil {
			return err
		}
		accID, pay, err := resolve_payment.Account(ctx, uc.accounts, uc.clock, input.OrganizerID, input.PaymentAccountID, input.NewPaymentAccount)
		if err != nil {
			return err
		}
		if err := c.AdminApply(
			input.OrganizerID, lotType,
			input.Location, input.ObjectName, input.AuctionURL, input.AnalysisNote,
			input.PurchasePrice, input.ExpectedSalePrice, input.PreparationCost, input.MinContribution,
			saleAt, fundEnds, auctionAt, taxMode,
			input.InvestorShareBps, input.OrganizerShareBps, input.DepositShareBps,
			accID, pay, now,
		); err != nil {
			return err
		}
		if err := uc.coinvests.Update(ctx, c); err != nil {
			return err
		}
		result = c
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
