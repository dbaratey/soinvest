package coinvest

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
)

type Status string

const (
	StatusObjectFound       Status = "object_found"
	StatusPendingClubReview Status = "pending_club_review"
	StatusFunding           Status = "funding" // сбор задатка
	StatusRejected          Status = "rejected"
	StatusWithdrawn         Status = "withdrawn"
	StatusDepositCollected  Status = "deposit_collected" // задаток собран, идём на торги
	StatusRemainingFunding  Status = "remaining_funding" // после победы — сбор остатка
	StatusMoneyCollected    Status = "money_collected"   // полная сумма собрана
	StatusObjectPurchased   Status = "object_purchased"  // устаревший: выкуплен до схемы с задатком
	StatusAuctionLost       Status = "auction_lost"
	StatusObjectPrepared    Status = "object_prepared"
	StatusObjectSold        Status = "object_sold"
)

// MinDepositShareBps — минимальный задаток: 10% цели сбора.
const MinDepositShareBps = 1000

// TaxMode — режим налогообложения перепродажи.
type TaxMode string

const (
	// TaxModeDR13 — 13% Д-Р: налог с разницы (продажа − покупка − подготовка).
	TaxModeDR13 TaxMode = "dr_13"
	// TaxModeDR7 — 7% Д-Р: льготный налог с разницы (продажа − покупка − подготовка).
	TaxModeDR7 TaxMode = "dr_7"
	// TaxModeD7 — 7% Д: налог с цены продажи.
	TaxModeD7 TaxMode = "d_7"
	// TaxModeFiz13 — 13% ФИЗ: налог с (продажа − покупка), без расходов на подготовку.
	TaxModeFiz13 TaxMode = "fiz_13"
)

func ParseTaxMode(s string) (TaxMode, error) {
	switch TaxMode(strings.TrimSpace(s)) {
	case TaxModeDR13, TaxModeDR7, TaxModeD7, TaxModeFiz13:
		return TaxMode(strings.TrimSpace(s)), nil
	default:
		return "", domain.Invalid("Выберите режим налога: 13% Д-Р, 7% Д-Р, 7% Д или 13% ФИЗ")
	}
}

func (m TaxMode) RateBps() int {
	switch m {
	case TaxModeD7, TaxModeDR7:
		return 700
	case TaxModeDR13, TaxModeFiz13:
		return 1300
	default:
		return 0
	}
}

func (m TaxMode) Label() string {
	switch m {
	case TaxModeDR13:
		return "13% Д-Р"
	case TaxModeDR7:
		return "7% Д-Р"
	case TaxModeD7:
		return "7% Д"
	case TaxModeFiz13:
		return "13% ФИЗ"
	default:
		return string(m)
	}
}

func (s Status) IsArchived() bool {
	return s == StatusObjectSold || s == StatusAuctionLost || s == StatusWithdrawn
}

func (s Status) VisibleToInvestors() bool {
	return s == StatusFunding || s == StatusRemainingFunding
}

func (s Status) IsCollecting() bool {
	return s == StatusFunding || s == StatusRemainingFunding
}

type CoinvestResale struct {
	ID                    uuid.UUID
	OrganizerID           uuid.UUID
	LotNumber             string
	LotType               LotType
	Location              string
	ObjectName            string
	AuctionURL            string
	AnalysisNote          string
	PurchasePrice         int64
	ExpectedSalePrice     int64
	PreparationCost       int64
	MinContribution       int64
	ExpectedSaleAt        time.Time
	FundingEndsAt         time.Time
	AuctionAt             time.Time
	ExpectedDays          int
	TaxMode               TaxMode
	InvestorShareBps      int
	OrganizerShareBps     int
	DepositShareBps       int // доля задатка от цели сбора, ≥ 10%
	Status                Status
	FundingTarget         int64
	FundedConfirmed       int64
	PledgedConfirmed      int64 // сумма подтверждённых заявок (полная, не задаток)
	ActualPurchasePrice   *int64
	ActualSalePrice       *int64
	ActualPreparationCost *int64
	PurchasedAt           *time.Time
	PreparedAt            *time.Time
	SoldAt                *time.Time
	CreatedAt             time.Time
	UpdatedAt             time.Time
	RejectionNote         string
	ClubFee               int64 // 10% прибыли клубу, фиксируется при продаже

	PaymentAccountID *uuid.UUID
	PayeeName        string
	PayeeINN         string
	PayeeKPP         string
	BankName         string
	BankBIC          string
	BankAccount      string
	BankCorrAccount  string
}

type StatusHistoryEntry struct {
	ID         uuid.UUID
	CoinvestID uuid.UUID
	Status     Status
	Note       string
	CreatedAt  time.Time
}

type draftFields struct {
	Location          string
	ObjectName        string
	AuctionURL        string
	AnalysisNote      string
	PurchasePrice     int64
	ExpectedSalePrice int64
	PreparationCost   int64
	MinContribution   int64
	ExpectedSaleAt    time.Time
	FundingEndsAt     time.Time
	AuctionAt         time.Time
	ExpectedDays      int
	TaxMode           TaxMode
	InvestorShareBps  int
	OrganizerShareBps int
	DepositShareBps   int
	FundingTarget     int64
}

func NormalizeAnalysisNote(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", domain.Invalid("Укажите результат анализа по лоту")
	}
	if len([]rune(s)) > 10000 {
		return "", domain.Invalid("Анализ слишком длинный (макс. 10 000 символов)")
	}
	return s, nil
}

func parseDraft(
	location, objectName, auctionURL, analysisNote string,
	purchasePrice, expectedSalePrice, preparationCost, minContribution int64,
	expectedSaleAt, fundingEndsAt, auctionAt time.Time,
	taxMode TaxMode, investorShareBps, organizerShareBps, depositShareBps int,
	now time.Time,
	allowPastDates bool,
) (draftFields, error) {
	location = strings.TrimSpace(location)
	objectName = strings.TrimSpace(objectName)
	auctionURL = strings.TrimSpace(auctionURL)

	if location == "" {
		return draftFields{}, domain.Invalid("Укажите локацию объекта")
	}
	if objectName == "" {
		return draftFields{}, domain.Invalid("Укажите название объекта")
	}
	if auctionURL == "" {
		return draftFields{}, domain.Invalid("Укажите ссылку на лот на торгах")
	}
	analysisNote, err := NormalizeAnalysisNote(analysisNote)
	if err != nil {
		return draftFields{}, err
	}
	if purchasePrice <= 0 {
		return draftFields{}, domain.Invalid("Цена покупки должна быть больше 0")
	}
	if expectedSalePrice <= 0 {
		return draftFields{}, domain.Invalid("Ожидаемая цена продажи должна быть больше 0")
	}
	if preparationCost < 0 {
		return draftFields{}, domain.Invalid("Стоимость подготовки не может быть отрицательной")
	}
	fundingTarget := purchasePrice + preparationCost
	if depositShareBps == 0 {
		depositShareBps = MinDepositShareBps
	}
	if depositShareBps < MinDepositShareBps || depositShareBps > 10000 {
		return draftFields{}, domain.Invalid("Задаток должен быть от 10% до 100% цели сбора")
	}
	if minContribution <= 0 {
		return draftFields{}, domain.Invalid("Минимальная сумма заявки должна быть больше 0")
	}
	if minContribution > fundingTarget {
		return draftFields{}, domain.Invalid("Минимальная сумма заявки не может быть больше цели сбора")
	}

	startDay := dateOnly(now)
	saleDay := dateOnly(expectedSaleAt)
	fundDay := dateOnly(fundingEndsAt)
	auctionDay := dateOnly(auctionAt)
	expectedDays := int(saleDay.Sub(startDay).Hours() / 24)
	if !allowPastDates {
		if !saleDay.After(startDay) || expectedDays <= 0 {
			return draftFields{}, domain.Invalid("Предполагаемый срок продажи должен быть позже сегодняшней даты")
		}
		if !fundDay.After(startDay) {
			return draftFields{}, domain.Invalid("Дата окончания сбора должна быть позже сегодняшней даты")
		}
		if !auctionDay.After(startDay) {
			return draftFields{}, domain.Invalid("Дата торгов должна быть позже сегодняшней даты")
		}
	} else if expectedDays <= 0 {
		expectedDays = 1
	}
	if fundDay.After(auctionDay) {
		return draftFields{}, domain.Invalid("Дата окончания сбора не может быть позже даты торгов")
	}
	if auctionDay.After(saleDay) {
		return draftFields{}, domain.Invalid("Дата торгов не может быть позже срока продажи")
	}
	if _, err := ParseTaxMode(string(taxMode)); err != nil {
		return draftFields{}, err
	}
	if investorShareBps < 0 || organizerShareBps < 0 {
		return draftFields{}, domain.Invalid("Доли инвесторов и организатора не могут быть отрицательными")
	}
	if investorShareBps+organizerShareBps+ClubShareBps != 10000 {
		return draftFields{}, domain.Invalid("Сумма долей инвесторов, организатора и клуба (10%) должна быть ровно 100%")
	}

	return draftFields{
		Location:          location,
		ObjectName:        objectName,
		AuctionURL:        auctionURL,
		AnalysisNote:      analysisNote,
		PurchasePrice:     purchasePrice,
		ExpectedSalePrice: expectedSalePrice,
		PreparationCost:   preparationCost,
		MinContribution:   minContribution,
		ExpectedSaleAt:    saleDay,
		FundingEndsAt:     fundDay,
		AuctionAt:         auctionDay,
		ExpectedDays:      expectedDays,
		TaxMode:           taxMode,
		InvestorShareBps:  investorShareBps,
		OrganizerShareBps: organizerShareBps,
		DepositShareBps:   depositShareBps,
		FundingTarget:     fundingTarget,
	}, nil
}

func New(
	organizerID uuid.UUID,
	lotType LotType,
	location, objectName, auctionURL, analysisNote string,
	purchasePrice, expectedSalePrice, preparationCost, minContribution int64,
	expectedSaleAt, fundingEndsAt, auctionAt time.Time,
	taxMode TaxMode, investorShareBps, organizerShareBps, depositShareBps int,
	paymentAccountID uuid.UUID, pay PaymentDetails,
	now time.Time,
) (*CoinvestResale, error) {
	if _, err := ParseLotType(string(lotType)); err != nil {
		return nil, err
	}
	d, err := parseDraft(
		location, objectName, auctionURL, analysisNote,
		purchasePrice, expectedSalePrice, preparationCost, minContribution,
		expectedSaleAt, fundingEndsAt, auctionAt, taxMode, investorShareBps, organizerShareBps, depositShareBps, now, false,
	)
	if err != nil {
		return nil, err
	}

	id := uuid.New()
	lotNumber := "L-" + now.UTC().Format("20060102") + "-" + strings.ToUpper(strings.ReplaceAll(id.String(), "-", "")[:4])
	c := &CoinvestResale{
		ID:                id,
		OrganizerID:       organizerID,
		LotNumber:         lotNumber,
		LotType:           lotType,
		Location:          d.Location,
		ObjectName:        d.ObjectName,
		AuctionURL:        d.AuctionURL,
		AnalysisNote:      d.AnalysisNote,
		PurchasePrice:     d.PurchasePrice,
		ExpectedSalePrice: d.ExpectedSalePrice,
		PreparationCost:   d.PreparationCost,
		MinContribution:   d.MinContribution,
		ExpectedSaleAt:    d.ExpectedSaleAt,
		FundingEndsAt:     d.FundingEndsAt,
		AuctionAt:         d.AuctionAt,
		ExpectedDays:      d.ExpectedDays,
		TaxMode:           d.TaxMode,
		InvestorShareBps:  d.InvestorShareBps,
		OrganizerShareBps: d.OrganizerShareBps,
		DepositShareBps:   d.DepositShareBps,
		Status:            StatusObjectFound,
		FundingTarget:     d.FundingTarget,
		FundedConfirmed:   0,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	if err := c.ApplyPaymentFromAccount(paymentAccountID, pay); err != nil {
		return nil, err
	}
	return c, nil
}

// UpdateDraft updates lot terms while draft or after club rejection (before re-submit).
func (c *CoinvestResale) UpdateDraft(
	lotType LotType,
	location, objectName, auctionURL, analysisNote string,
	purchasePrice, expectedSalePrice, preparationCost, minContribution int64,
	expectedSaleAt, fundingEndsAt, auctionAt time.Time,
	taxMode TaxMode, investorShareBps, organizerShareBps, depositShareBps int,
	paymentAccountID uuid.UUID, pay PaymentDetails,
	now time.Time,
) error {
	if c.Status != StatusObjectFound && c.Status != StatusRejected {
		return domain.ErrInvalidTransition
	}
	if _, err := ParseLotType(string(lotType)); err != nil {
		return err
	}
	d, err := parseDraft(
		location, objectName, auctionURL, analysisNote,
		purchasePrice, expectedSalePrice, preparationCost, minContribution,
		expectedSaleAt, fundingEndsAt, auctionAt, taxMode, investorShareBps, organizerShareBps, depositShareBps, now, false,
	)
	if err != nil {
		return err
	}
	c.LotType = lotType
	c.Location = d.Location
	c.ObjectName = d.ObjectName
	c.AuctionURL = d.AuctionURL
	c.AnalysisNote = d.AnalysisNote
	c.PurchasePrice = d.PurchasePrice
	c.ExpectedSalePrice = d.ExpectedSalePrice
	c.PreparationCost = d.PreparationCost
	c.MinContribution = d.MinContribution
	c.ExpectedSaleAt = d.ExpectedSaleAt
	c.FundingEndsAt = d.FundingEndsAt
	c.AuctionAt = d.AuctionAt
	c.ExpectedDays = d.ExpectedDays
	c.TaxMode = d.TaxMode
	c.InvestorShareBps = d.InvestorShareBps
	c.OrganizerShareBps = d.OrganizerShareBps
	c.DepositShareBps = d.DepositShareBps
	c.FundingTarget = d.FundingTarget
	if err := c.ApplyPaymentFromAccount(paymentAccountID, pay); err != nil {
		return err
	}
	c.UpdatedAt = now
	return nil
}

// AdminApply updates lot terms regardless of status (admin only).
func (c *CoinvestResale) AdminApply(
	organizerID uuid.UUID,
	lotType LotType,
	location, objectName, auctionURL, analysisNote string,
	purchasePrice, expectedSalePrice, preparationCost, minContribution int64,
	expectedSaleAt, fundingEndsAt, auctionAt time.Time,
	taxMode TaxMode, investorShareBps, organizerShareBps, depositShareBps int,
	paymentAccountID uuid.UUID, pay PaymentDetails,
	now time.Time,
) error {
	if organizerID == uuid.Nil {
		return domain.Invalid("Укажите организатора лота")
	}
	if _, err := ParseLotType(string(lotType)); err != nil {
		return err
	}
	d, err := parseDraft(
		location, objectName, auctionURL, analysisNote,
		purchasePrice, expectedSalePrice, preparationCost, minContribution,
		expectedSaleAt, fundingEndsAt, auctionAt, taxMode, investorShareBps, organizerShareBps, depositShareBps, now, true,
	)
	if err != nil {
		return err
	}
	c.OrganizerID = organizerID
	c.LotType = lotType
	c.Location = d.Location
	c.ObjectName = d.ObjectName
	c.AuctionURL = d.AuctionURL
	c.AnalysisNote = d.AnalysisNote
	c.PurchasePrice = d.PurchasePrice
	c.ExpectedSalePrice = d.ExpectedSalePrice
	c.PreparationCost = d.PreparationCost
	c.MinContribution = d.MinContribution
	c.ExpectedSaleAt = d.ExpectedSaleAt
	c.FundingEndsAt = d.FundingEndsAt
	c.AuctionAt = d.AuctionAt
	c.ExpectedDays = d.ExpectedDays
	c.TaxMode = d.TaxMode
	c.InvestorShareBps = d.InvestorShareBps
	c.OrganizerShareBps = d.OrganizerShareBps
	c.DepositShareBps = d.DepositShareBps
	c.FundingTarget = d.FundingTarget
	if err := c.ApplyPaymentFromAccount(paymentAccountID, pay); err != nil {
		return err
	}
	c.UpdatedAt = now
	return nil
}

// IsOpenForFunding — лот принимает новые заявки на этапе сбора задатка до FundingEndsAt.
func (c *CoinvestResale) IsOpenForFunding(now time.Time) bool {
	if c.Status != StatusFunding {
		return false
	}
	return !dateOnly(now).After(dateOnly(c.FundingEndsAt))
}

// AcceptsContributionAmount checks min ticket vs remaining pledge room.
// reservedPending — сумма уже поданных (pending) заявок по лоту; она резервирует остаток цели.
func (c *CoinvestResale) AcceptsContributionAmount(amount, reservedPending int64) error {
	if amount <= 0 {
		return domain.Invalid("Сумма заявки должна быть больше 0")
	}
	if reservedPending < 0 {
		reservedPending = 0
	}
	rem := c.RemainingToPledge() - reservedPending
	if rem < 0 {
		rem = 0
	}
	if amount > rem {
		return domain.ErrOverFunding
	}
	if amount < c.MinContribution && rem >= c.MinContribution {
		return domain.Invalid("Сумма заявки меньше минимальной для этого лота")
	}
	return nil
}

func dateOnly(t time.Time) time.Time {
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC)
}

// CalcTax считает налог по режиму лота.
func (c *CoinvestResale) CalcTax(sale, purchase, prep int64) int64 {
	switch c.TaxMode {
	case TaxModeDR13:
		base := sale - purchase - prep
		if base < 0 {
			return 0
		}
		return base * 1300 / 10000
	case TaxModeDR7:
		base := sale - purchase - prep
		if base < 0 {
			return 0
		}
		return base * 700 / 10000
	case TaxModeD7:
		return sale * 700 / 10000
	case TaxModeFiz13:
		base := sale - purchase
		if base < 0 {
			return 0
		}
		return base * 1300 / 10000
	default:
		return 0
	}
}

// ClubShareBps — доля клуба в split: 10% прибыли после налога (инв. + орг. + клуб = 10000).
const ClubShareBps = 1000

// SplitProfit делит прибыль после налога по пропорции лота: инв. / орг. / клуб, в сумме 100%.
// Клуб всегда ClubShareBps от прибыли. Округление в рублях относится на организатора.
// При убытке клуб и инвесторы получают 0, минус относится на организатора.
func SplitProfit(profit int64, investorShareBps int) (investorPool, organizerAmount, clubAmount int64) {
	if profit <= 0 {
		return 0, profit, 0
	}
	clubAmount = profit * ClubShareBps / 10000
	investorPool = profit * int64(investorShareBps) / 10000
	organizerAmount = profit - clubAmount - investorPool
	return investorPool, organizerAmount, clubAmount
}

// ExpectedAnnualYieldPct — ожидаемая доходность инвесторов в % годовых
// от доли прибыли инвесторов к цели сбора, аннуализированная по expected_days.
// Прибыль считается после налога; доля инвесторов — из split лота (например 70% при 70-20-10).
func (c *CoinvestResale) ExpectedAnnualYieldPct() float64 {
	if c.ExpectedDays <= 0 || c.FundingTarget <= 0 {
		return 0
	}
	tax := c.CalcTax(c.ExpectedSalePrice, c.PurchasePrice, c.PreparationCost)
	profit := c.ExpectedSalePrice - tax - c.PurchasePrice - c.PreparationCost
	investorPool, _, _ := SplitProfit(profit, c.InvestorShareBps)
	periodReturn := float64(investorPool) / float64(c.FundingTarget)
	return periodReturn * 365.0 / float64(c.ExpectedDays) * 100
}

// DepositTarget — сумма задатка в рублях (доля от цели сбора).
func (c *CoinvestResale) DepositTarget() int64 {
	if c.FundingTarget <= 0 {
		return 0
	}
	bps := c.DepositShareBps
	if bps < MinDepositShareBps {
		bps = MinDepositShareBps
	}
	if bps > 10000 {
		bps = 10000
	}
	t := c.FundingTarget * int64(bps) / 10000
	if t < 1 {
		t = 1
	}
	if t > c.FundingTarget {
		return c.FundingTarget
	}
	return t
}

// FundingCap — потолок прогресса: всегда полная цель (заявки, затем деньги).
func (c *CoinvestResale) FundingCap() int64 {
	return c.FundingTarget
}

func (c *CoinvestResale) RemainingToPledge() int64 {
	rem := c.FundingTarget - c.PledgedConfirmed
	if rem < 0 {
		return 0
	}
	return rem
}

func (c *CoinvestResale) RemainingCashToCollect() int64 {
	rem := c.FundingTarget - c.FundedConfirmed
	if rem < 0 {
		return 0
	}
	return rem
}

// RemainingToFund — сколько ещё нужно на текущем этапе: заявки (сбор задатка) или деньги (сбор остатка).
func (c *CoinvestResale) RemainingToFund() int64 {
	if c.Status == StatusFunding {
		return c.RemainingToPledge()
	}
	if c.Status == StatusRemainingFunding {
		return c.RemainingCashToCollect()
	}
	return 0
}

func (c *CoinvestResale) transition(to Status, now time.Time) error {
	allowed := map[Status][]Status{
		StatusObjectFound:       {StatusPendingClubReview},
		StatusPendingClubReview: {StatusFunding, StatusRejected},
		StatusRejected:          {StatusPendingClubReview, StatusWithdrawn},
		StatusFunding:           {StatusDepositCollected},
		StatusDepositCollected:  {StatusRemainingFunding, StatusAuctionLost},
		StatusRemainingFunding:  {StatusMoneyCollected},
		StatusMoneyCollected:    {StatusObjectPrepared},
		StatusObjectPurchased:   {StatusObjectPrepared},
		StatusObjectPrepared:    {StatusObjectSold},
	}
	ok := false
	for _, next := range allowed[c.Status] {
		if next == to {
			ok = true
			break
		}
	}
	if !ok {
		return domain.ErrInvalidTransition
	}
	c.Status = to
	c.UpdatedAt = now
	return nil
}

func (c *CoinvestResale) SubmitForReview(now time.Time) error {
	if err := c.transition(StatusPendingClubReview, now); err != nil {
		return err
	}
	c.RejectionNote = ""
	return nil
}

func (c *CoinvestResale) Approve(now time.Time) error {
	return c.transition(StatusFunding, now)
}

func (c *CoinvestResale) Reject(note string, now time.Time) error {
	if err := c.transition(StatusRejected, now); err != nil {
		return err
	}
	note = strings.TrimSpace(note)
	if note == "" {
		note = "Отклонено клубом"
	}
	c.RejectionNote = note
	return nil
}

// Withdraw moves a rejected lot to archive when the organizer will not resubmit.
func (c *CoinvestResale) Withdraw(now time.Time) error {
	return c.transition(StatusWithdrawn, now)
}

func (c *CoinvestResale) AddConfirmedFunds(amount int64, now time.Time) error {
	if !c.Status.IsCollecting() {
		return domain.ErrInvalidTransition
	}
	if amount <= 0 {
		return domain.ErrInvalidInput
	}
	if c.Status == StatusRemainingFunding && amount > c.RemainingCashToCollect() {
		return domain.ErrOverFunding
	}
	c.FundedConfirmed += amount
	c.UpdatedAt = now
	if c.Status == StatusRemainingFunding && c.FundedConfirmed >= c.FundingTarget {
		return c.transition(StatusMoneyCollected, now)
	}
	return nil
}

// AddConfirmedPledge учитывает полную заявку. Задаток закрывается, когда заявки набрали цель.
func (c *CoinvestResale) AddConfirmedPledge(amount int64, now time.Time) error {
	if c.Status != StatusFunding {
		return domain.ErrInvalidTransition
	}
	if amount <= 0 {
		return domain.ErrInvalidInput
	}
	if amount > c.RemainingToPledge() {
		return domain.ErrOverFunding
	}
	c.PledgedConfirmed += amount
	c.UpdatedAt = now
	if c.PledgedConfirmed >= c.FundingTarget {
		return c.transition(StatusDepositCollected, now)
	}
	return nil
}

func (c *CoinvestResale) MarkAuctionWon(actualPurchase int64, now time.Time) error {
	if actualPurchase <= 0 {
		return domain.ErrInvalidInput
	}
	if err := c.transition(StatusRemainingFunding, now); err != nil {
		return err
	}
	c.ActualPurchasePrice = &actualPurchase
	c.PurchasedAt = &now
	if c.FundedConfirmed >= c.FundingTarget {
		return c.transition(StatusMoneyCollected, now)
	}
	return nil
}

func (c *CoinvestResale) MarkAuctionLost(now time.Time) error {
	return c.transition(StatusAuctionLost, now)
}

func (c *CoinvestResale) MarkPrepared(actualPrep int64, now time.Time) error {
	if actualPrep < 0 {
		return domain.ErrInvalidInput
	}
	if err := c.transition(StatusObjectPrepared, now); err != nil {
		return err
	}
	c.ActualPreparationCost = &actualPrep
	c.PreparedAt = &now
	return nil
}

func (c *CoinvestResale) MarkSold(actualSale int64, now time.Time) error {
	if actualSale <= 0 {
		return domain.ErrInvalidInput
	}
	if err := c.transition(StatusObjectSold, now); err != nil {
		return err
	}
	c.ActualSalePrice = &actualSale
	c.SoldAt = &now
	return nil
}

// ProfitAfterTax returns net profit after tax and costs. Negative means loss.
func (c *CoinvestResale) ProfitAfterTax() (int64, error) {
	if c.ActualSalePrice == nil || c.ActualPurchasePrice == nil || c.ActualPreparationCost == nil {
		return 0, domain.ErrInvalidInput
	}
	sale := *c.ActualSalePrice
	purchase := *c.ActualPurchasePrice
	prep := *c.ActualPreparationCost
	tax := c.CalcTax(sale, purchase, prep)
	return sale - tax - purchase - prep, nil
}
