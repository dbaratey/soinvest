package create_coinvest

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
	"github.com/soinvest/soinvest/backend/internal/ports/in"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
	"github.com/soinvest/soinvest/backend/internal/usecase/resolve_payment"
)

type UseCase struct {
	coinvests out.CoinvestRepository
	accounts  out.BankAccountRepository
	tx        out.TxManager
	clock     out.Clock
}

func New(coinvests out.CoinvestRepository, accounts out.BankAccountRepository, tx out.TxManager, clock out.Clock) *UseCase {
	return &UseCase{coinvests: coinvests, accounts: accounts, tx: tx, clock: clock}
}

func (uc *UseCase) Execute(ctx context.Context, input in.CreateCoinvestInput) (*coinvest.CoinvestResale, error) {
	now := uc.clock.Now().UTC()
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

	var c *coinvest.CoinvestResale
	err = uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		accID, pay, err := resolve_payment.Account(ctx, uc.accounts, uc.clock, input.OrganizerID, input.PaymentAccountID, input.NewPaymentAccount)
		if err != nil {
			return err
		}
		c, err = coinvest.New(
			input.OrganizerID, lotType,
			input.Location, input.ObjectName, input.AuctionURL, input.AnalysisNote,
			input.PurchasePrice, input.ExpectedSalePrice, input.PreparationCost, input.MinContribution,
			saleAt, fundEnds, auctionAt, taxMode,
			input.InvestorShareBps, input.OrganizerShareBps, input.DepositShareBps, accID, pay, now,
		)
		if err != nil {
			return err
		}
		if err := uc.coinvests.Create(ctx, c); err != nil {
			return err
		}
		return uc.coinvests.AddStatusHistory(ctx, &coinvest.StatusHistoryEntry{
			ID: uuid.New(), CoinvestID: c.ID, Status: c.Status, Note: "Объект найден", CreatedAt: now,
		})
	})
	if err != nil {
		return nil, err
	}
	return c, nil
}
