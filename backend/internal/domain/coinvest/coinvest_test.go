package coinvest_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
)

func testPay() coinvest.PaymentDetails {
	return coinvest.PaymentDetails{
		PayeeName:       "ООО Соинвест Демо",
		PayeeINN:        "7707083893",
		PayeeKPP:        "770701001",
		BankName:        "ПАО Сбербанк",
		BankBIC:         "044525225",
		BankAccount:     "40702810938000000000",
		BankCorrAccount: "30101810400000000225",
	}
}

func TestNewValidationMessages(t *testing.T) {
	now := time.Date(2026, 7, 27, 12, 0, 0, 0, time.UTC)
	id := uuid.New()
	sale := now.AddDate(0, 0, 90)
	fund := now.AddDate(0, 0, 30)
	auction := now.AddDate(0, 0, 45)
	pay := testPay()

	_, err := coinvest.New(id, coinvest.LotTypeApartment, "", "obj", "https://x", "анализ", 1, 1, 0, 1, sale, fund, auction, coinvest.TaxModeDR13, 7000, 3000, 1000, uuid.New(), pay, now)
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}

	accID := uuid.New()
	c, err := coinvest.New(id, coinvest.LotTypeApartment, "loc", "obj", "https://x", "Краткий анализ лота", 5_000_000, 6_500_000, 200_000, 100_000, sale, fund, auction, coinvest.TaxModeDR13, 7000, 2000, 1000, accID, pay, now)
	if err != nil {
		t.Fatal(err)
	}
	if c.AnalysisNote != "Краткий анализ лота" {
		t.Fatalf("analysis: %q", c.AnalysisNote)
	}
	if c.PaymentAccountID == nil || *c.PaymentAccountID != accID {
		t.Fatalf("payment account id: %v", c.PaymentAccountID)
	}
	if c.FundingEndsAt.Format("2006-01-02") != "2026-08-26" {
		t.Fatalf("funding ends: %v", c.FundingEndsAt)
	}
	if c.AuctionAt.Format("2006-01-02") != "2026-09-10" {
		t.Fatalf("auction: %v", c.AuctionAt)
	}
	if c.BankAccount != pay.BankAccount {
		t.Fatalf("bank account: %s", c.BankAccount)
	}

	payload, err := c.PaymentQRPayload(100_000)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(payload, "ST00012|") {
		t.Fatalf("payload prefix: %s", payload)
	}
	if !strings.Contains(payload, "Sum=10000000") {
		t.Fatalf("sum kopecks missing: %s", payload)
	}
	if !strings.Contains(payload, "Purpose="+coinvest.PaymentPurpose) {
		t.Fatalf("purpose missing: %s", payload)
	}

	err = c.UpdateDraft(coinvest.LotTypeApartment, "Москва", "2к", "https://y", "Обновлённый анализ", 4_000_000, 5_500_000, 100_000, 50_000, sale, fund, auction, coinvest.TaxModeD7, 7000, 2000, 1000, accID, pay, now)
	if err != nil {
		t.Fatal(err)
	}
}

func TestSplitProfit(t *testing.T) {
	inv, org, club := coinvest.SplitProfit(1_000_000, 7000)
	if club != 100_000 {
		t.Fatalf("club 70-20-10: got %d", club)
	}
	if inv != 700_000 {
		t.Fatalf("investors 70-20-10: got %d", inv)
	}
	if org != 200_000 {
		t.Fatalf("organizer 70-20-10: got %d", org)
	}
	inv, org, club = coinvest.SplitProfit(1_000_000, 6000)
	if club != 100_000 || inv != 600_000 || org != 300_000 {
		t.Fatalf("60-30-10: inv=%d org=%d club=%d", inv, org, club)
	}
	inv, org, club = coinvest.SplitProfit(-50_000, 7000)
	if inv != 0 || club != 0 || org != -50_000 {
		t.Fatalf("loss: inv=%d org=%d club=%d", inv, org, club)
	}
}

func TestShareMustIncludeClub(t *testing.T) {
	now := time.Date(2026, 7, 27, 12, 0, 0, 0, time.UTC)
	sale := now.AddDate(0, 0, 90)
	fund := now.AddDate(0, 0, 30)
	auction := now.AddDate(0, 0, 45)
	pay := testPay()
	_, err := coinvest.New(uuid.New(), coinvest.LotTypeApartment, "loc", "obj", "https://x", "анализ лота", 1, 1, 0, 1, sale, fund, auction, coinvest.TaxModeDR13, 7000, 3000, 1000, uuid.New(), pay, now)
	if err == nil {
		t.Fatal("70+30 without club should fail")
	}
}

func TestCalcTaxModes(t *testing.T) {
	c := &coinvest.CoinvestResale{TaxMode: coinvest.TaxModeDR13}
	if got := c.CalcTax(6_500_000, 5_000_000, 200_000); got != 169_000 {
		t.Fatalf("dr_13: got %d", got)
	}
	c.TaxMode = coinvest.TaxModeDR7
	if got := c.CalcTax(6_500_000, 5_000_000, 200_000); got != 91_000 {
		t.Fatalf("dr_7: got %d", got)
	}
}

func TestIsOpenForFunding(t *testing.T) {
	now := time.Date(2026, 7, 27, 12, 0, 0, 0, time.UTC)
	c := &coinvest.CoinvestResale{
		Status:        coinvest.StatusFunding,
		FundingEndsAt: time.Date(2026, 7, 27, 0, 0, 0, 0, time.UTC),
	}
	if !c.IsOpenForFunding(now) {
		t.Fatal("end day inclusive")
	}
	c.FundingEndsAt = time.Date(2026, 7, 26, 0, 0, 0, 0, time.UTC)
	if c.IsOpenForFunding(now) {
		t.Fatal("should be closed after end")
	}
	c.Status = coinvest.StatusMoneyCollected
	c.FundingEndsAt = time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	if c.IsOpenForFunding(now) {
		t.Fatal("money_collected not open")
	}
	c.Status = coinvest.StatusRemainingFunding
	if c.IsOpenForFunding(now) {
		t.Fatal("remaining funding does not take new applications")
	}
}

func TestDepositThenRemaining(t *testing.T) {
	now := time.Date(2026, 7, 27, 12, 0, 0, 0, time.UTC)
	c := &coinvest.CoinvestResale{
		Status:          coinvest.StatusFunding,
		FundingTarget:   5_200_000,
		DepositShareBps: 1000,
		FundedConfirmed: 0,
	}
	if c.DepositTarget() != 520_000 {
		t.Fatalf("deposit target: %d", c.DepositTarget())
	}
	if c.RemainingToFund() != 5_200_000 {
		t.Fatalf("pledge remaining: %d", c.RemainingToFund())
	}
	if err := c.AddConfirmedFunds(520_000, now); err != nil {
		t.Fatal(err)
	}
	if c.Status != coinvest.StatusFunding {
		t.Fatalf("cash alone does not close deposit: %s", c.Status)
	}
	if err := c.AddConfirmedPledge(5_200_000, now); err != nil {
		t.Fatal(err)
	}
	if c.Status != coinvest.StatusDepositCollected {
		t.Fatalf("after pledges: %s", c.Status)
	}
	if err := c.MarkAuctionWon(5_000_000, now); err != nil {
		t.Fatal(err)
	}
	if c.Status != coinvest.StatusRemainingFunding {
		t.Fatalf("after win: %s", c.Status)
	}
	if c.RemainingToFund() != 4_680_000 {
		t.Fatalf("remaining: %d", c.RemainingToFund())
	}
	if err := c.AddConfirmedFunds(4_680_000, now); err != nil {
		t.Fatal(err)
	}
	if c.Status != coinvest.StatusMoneyCollected {
		t.Fatalf("after remainder: %s", c.Status)
	}
}

func TestMinContributionVsFullTarget(t *testing.T) {
	now := time.Date(2026, 7, 27, 12, 0, 0, 0, time.UTC)
	sale := now.AddDate(0, 0, 90)
	fund := now.AddDate(0, 0, 30)
	auction := now.AddDate(0, 0, 45)
	pay := testPay()
	// цель 5.2 млн, задаток 10% = 520 тыс, минимум 1 млн — больше задатка, меньше цели
	c, err := coinvest.New(uuid.New(), coinvest.LotTypeApartment, "loc", "obj", "https://x", "анализ лота",
		5_000_000, 6_500_000, 200_000, 1_000_000, sale, fund, auction, coinvest.TaxModeDR13, 7000, 2000, 1000, uuid.New(), pay, now)
	if err != nil {
		t.Fatal(err)
	}
	if c.MinContribution != 1_000_000 {
		t.Fatalf("min: %d", c.MinContribution)
	}
	if c.DepositTarget() != 520_000 {
		t.Fatalf("deposit: %d", c.DepositTarget())
	}
	c.Status = coinvest.StatusFunding
	if err := c.AcceptsContributionAmount(520_000, 0); err == nil {
		t.Fatal("min ticket applies to full pledge, 520k should fail")
	}
	if err := c.AcceptsContributionAmount(1_000_000, 0); err != nil {
		t.Fatalf("1M pledge should pass: %v", err)
	}
	c.PledgedConfirmed = 4_300_000
	if err := c.AcceptsContributionAmount(900_000, 0); err != nil {
		t.Fatalf("last pledge piece below min is allowed: %v", err)
	}
}

func TestFullDepositSkipsRemaining(t *testing.T) {
	now := time.Date(2026, 7, 27, 12, 0, 0, 0, time.UTC)
	c := &coinvest.CoinvestResale{
		Status:          coinvest.StatusFunding,
		FundingTarget:   1_000_000,
		DepositShareBps: 10000,
		FundedConfirmed: 0,
	}
	if c.DepositTarget() != 1_000_000 {
		t.Fatalf("full deposit: %d", c.DepositTarget())
	}
	if err := c.AddConfirmedFunds(1_000_000, now); err != nil {
		t.Fatal(err)
	}
	if err := c.AddConfirmedPledge(1_000_000, now); err != nil {
		t.Fatal(err)
	}
	if c.Status != coinvest.StatusDepositCollected {
		t.Fatalf("after full deposit: %s", c.Status)
	}
	if err := c.MarkAuctionWon(900_000, now); err != nil {
		t.Fatal(err)
	}
	if c.Status != coinvest.StatusMoneyCollected {
		t.Fatalf("100%% deposit should skip remainder: %s", c.Status)
	}
}
