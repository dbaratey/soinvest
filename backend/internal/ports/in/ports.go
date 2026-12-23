package in

import (
	"context"
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain/audit"
	"github.com/soinvest/soinvest/backend/internal/domain/bankaccount"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
	"github.com/soinvest/soinvest/backend/internal/domain/contribution"
	"github.com/soinvest/soinvest/backend/internal/domain/document"
	"github.com/soinvest/soinvest/backend/internal/domain/payout"
	"github.com/soinvest/soinvest/backend/internal/domain/user"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
)

type RegisterInput struct {
	Email       string
	Password    string
	Name        string
	Role        user.Role
	Phone       string
	Telegram    string
	BirthDate   string // YYYY-MM-DD
	CompanyName string
	About       string
}

type RegisterResult struct {
	User    *user.User
	Message string
}

type AuthResult struct {
	Token string
	User  *user.User
}

type Register interface {
	Execute(ctx context.Context, in RegisterInput) (*RegisterResult, error)
}

type LoginInput struct {
	Email    string
	Password string
}

type Login interface {
	Execute(ctx context.Context, in LoginInput) (*AuthResult, error)
}

type SwitchRole interface {
	Execute(ctx context.Context, userID uuid.UUID, role user.Role) (*AuthResult, error)
}

type GetProfile interface {
	Execute(ctx context.Context, id uuid.UUID) (*user.User, error)
}

type ListPendingMembers interface {
	Execute(ctx context.Context) ([]*user.User, error)
}

type ApproveMember interface {
	Execute(ctx context.Context, userID uuid.UUID) (*user.User, error)
}

type RejectMember interface {
	Execute(ctx context.Context, userID uuid.UUID, note string) (*user.User, error)
}

type PaymentAccountInput struct {
	Label           string
	PayeeName       string
	PayeeINN        string
	PayeeKPP        string
	BankName        string
	BankBIC         string
	BankAccount     string
	BankCorrAccount string
}

type CreateCoinvestInput struct {
	OrganizerID       uuid.UUID
	LotType           string
	Location          string
	ObjectName        string
	AuctionURL        string
	AnalysisNote      string
	PurchasePrice     int64
	ExpectedSalePrice int64
	PreparationCost   int64
	MinContribution   int64
	ExpectedSaleAt    string // YYYY-MM-DD
	FundingEndsAt     string // YYYY-MM-DD
	AuctionAt         string // YYYY-MM-DD
	PaymentAccountID  uuid.UUID
	NewPaymentAccount *PaymentAccountInput // optional: create account then attach
	TaxMode           string
	InvestorShareBps  int
	OrganizerShareBps int
	DepositShareBps   int
}

type CreateCoinvest interface {
	Execute(ctx context.Context, in CreateCoinvestInput) (*coinvest.CoinvestResale, error)
}

type UpdateCoinvestInput struct {
	CoinvestID        uuid.UUID
	OrganizerID       uuid.UUID
	LotType           string
	Location          string
	ObjectName        string
	AuctionURL        string
	AnalysisNote      string
	PurchasePrice     int64
	ExpectedSalePrice int64
	PreparationCost   int64
	MinContribution   int64
	ExpectedSaleAt    string // YYYY-MM-DD
	FundingEndsAt     string // YYYY-MM-DD
	AuctionAt         string // YYYY-MM-DD
	PaymentAccountID  uuid.UUID
	NewPaymentAccount *PaymentAccountInput
	TaxMode           string
	InvestorShareBps  int
	OrganizerShareBps int
	DepositShareBps   int
}

type UpdateCoinvest interface {
	Execute(ctx context.Context, in UpdateCoinvestInput) (*coinvest.CoinvestResale, error)
}

type SubmitForReview interface {
	Execute(ctx context.Context, coinvestID, organizerID uuid.UUID) (*coinvest.CoinvestResale, error)
}

type ApproveCoinvest interface {
	Execute(ctx context.Context, coinvestID uuid.UUID) (*coinvest.CoinvestResale, error)
}

type RejectCoinvest interface {
	Execute(ctx context.Context, coinvestID uuid.UUID, note string) (*coinvest.CoinvestResale, error)
}

type WithdrawCoinvest interface {
	Execute(ctx context.Context, coinvestID, organizerID uuid.UUID) (*coinvest.CoinvestResale, error)
}

type RequestContributionInput struct {
	CoinvestID uuid.UUID
	InvestorID uuid.UUID
	Amount     int64
}

type RequestContribution interface {
	Execute(ctx context.Context, in RequestContributionInput) (*contribution.Contribution, error)
}

type ConfirmContribution interface {
	Execute(ctx context.Context, contributionID, organizerID uuid.UUID) (*contribution.Contribution, error)
}

type ConfirmRemainder interface {
	Execute(ctx context.Context, contributionID, organizerID uuid.UUID) (*contribution.Contribution, error)
}

type RejectContribution interface {
	Execute(ctx context.Context, contributionID, organizerID uuid.UUID) (*contribution.Contribution, error)
}

type MarkAuctionWonInput struct {
	CoinvestID     uuid.UUID
	OrganizerID    uuid.UUID
	ActualPurchase int64
}

type MarkAuctionWon interface {
	Execute(ctx context.Context, in MarkAuctionWonInput) (*coinvest.CoinvestResale, error)
}

type MarkAuctionLost interface {
	Execute(ctx context.Context, coinvestID, organizerID uuid.UUID) (*coinvest.CoinvestResale, error)
}

type MarkPreparedInput struct {
	CoinvestID  uuid.UUID
	OrganizerID uuid.UUID
	ActualPrep  int64
}

type MarkPrepared interface {
	Execute(ctx context.Context, in MarkPreparedInput) (*coinvest.CoinvestResale, error)
}

type MarkSoldInput struct {
	CoinvestID  uuid.UUID
	OrganizerID uuid.UUID
	ActualSale  int64
}

type MarkSold interface {
	Execute(ctx context.Context, in MarkSoldInput) (*coinvest.CoinvestResale, error)
}

type ConfirmPayout interface {
	Execute(ctx context.Context, payoutID, organizerID uuid.UUID) (*payout.Payout, error)
}

type ConfirmPayoutReceipt interface {
	Execute(ctx context.Context, payoutID, userID uuid.UUID, callerRole user.Role) (*payout.Payout, error)
}

type ConfirmRefund interface {
	Execute(ctx context.Context, contributionID, investorID uuid.UUID) (*contribution.Contribution, error)
}

type MarkRefundSent interface {
	Execute(ctx context.Context, contributionID, organizerID uuid.UUID) (*contribution.Contribution, error)
}

type MineCoinvestRow struct {
	Coinvest                  *coinvest.CoinvestResale
	PendingContributionCount  int
	PendingContributionAmount int64
	RefundPendingCount        int
	RefundPendingAmount       int64
}

type ListMineCoinvests interface {
	Execute(ctx context.Context, organizerID uuid.UUID, archived bool) ([]MineCoinvestRow, error)
}

type ListInvestorCoinvests interface {
	Execute(ctx context.Context) ([]*coinvest.CoinvestResale, error)
}

type ListClubQueue interface {
	Execute(ctx context.Context) ([]*coinvest.CoinvestResale, error)
}

type ListClubLots interface {
	Execute(ctx context.Context, archived bool) ([]*coinvest.CoinvestResale, error)
}

type CoinvestDetails struct {
	Coinvest         *coinvest.CoinvestResale
	AvailableToApply int64
}

type GetCoinvest interface {
	Execute(ctx context.Context, id, actorID uuid.UUID, role user.Role) (*CoinvestDetails, error)
}

type TimelineEntry struct {
	Status    coinvest.Status
	Note      string
	CreatedAt time.Time
}

type GetTimeline interface {
	Execute(ctx context.Context, coinvestID, actorID uuid.UUID, role user.Role) ([]TimelineEntry, error)
}

type ListContributions interface {
	Execute(ctx context.Context, coinvestID, actorID uuid.UUID, role user.Role) ([]*contribution.Contribution, error)
}

type ListPayouts interface {
	Execute(ctx context.Context, coinvestID, actorID uuid.UUID, role user.Role) ([]*payout.Payout, error)
}

type ListMyPayouts interface {
	Execute(ctx context.Context, userID uuid.UUID) ([]*payout.Payout, error)
}

type ListClubPayouts interface {
	Execute(ctx context.Context) ([]*payout.Payout, error)
}

type ListMyContributions interface {
	Execute(ctx context.Context, investorID uuid.UUID) ([]*contribution.Contribution, error)
}

type AdminCreateUserInput struct {
	Email          string
	Password       string
	Name           string
	Role           user.Role   // активная (опционально; иначе первая из Roles)
	Roles          []user.Role // если пусто — [Role]
	Phone          string
	Telegram       string
	BirthDate      string
	CompanyName    string
	About          string
	ApprovalStatus user.ApprovalStatus
}

type AdminUpdateUserInput struct {
	UserID         uuid.UUID
	Email          string
	Password       string // empty = keep
	Name           string
	Role           user.Role
	Roles          []user.Role
	Phone          string
	Telegram       string
	BirthDate      string
	CompanyName    string
	About          string
	ApprovalStatus user.ApprovalStatus
}

type AdminCreateCoinvestInput struct {
	OrganizerID       uuid.UUID
	LotType           string
	Location          string
	ObjectName        string
	AuctionURL        string
	AnalysisNote      string
	PurchasePrice     int64
	ExpectedSalePrice int64
	PreparationCost   int64
	MinContribution   int64
	ExpectedSaleAt    string
	FundingEndsAt     string
	AuctionAt         string
	PaymentAccountID  uuid.UUID
	NewPaymentAccount *PaymentAccountInput
	TaxMode           string
	InvestorShareBps  int
	OrganizerShareBps int
	DepositShareBps   int
}

type AdminUpdateCoinvestInput struct {
	CoinvestID        uuid.UUID
	OrganizerID       uuid.UUID
	LotType           string
	Location          string
	ObjectName        string
	AuctionURL        string
	AnalysisNote      string
	PurchasePrice     int64
	ExpectedSalePrice int64
	PreparationCost   int64
	MinContribution   int64
	ExpectedSaleAt    string
	FundingEndsAt     string
	AuctionAt         string
	PaymentAccountID  uuid.UUID
	NewPaymentAccount *PaymentAccountInput
	TaxMode           string
	InvestorShareBps  int
	OrganizerShareBps int
	DepositShareBps   int
}

type ListAllUsers interface {
	Execute(ctx context.Context) ([]*user.User, error)
}

type AdminCreateUser interface {
	Execute(ctx context.Context, in AdminCreateUserInput) (*user.User, error)
}

type AdminUpdateUser interface {
	Execute(ctx context.Context, in AdminUpdateUserInput) (*user.User, error)
}

type AdminDeleteUser interface {
	Execute(ctx context.Context, userID uuid.UUID) error
}

type ListAllCoinvests interface {
	Execute(ctx context.Context) ([]*coinvest.CoinvestResale, error)
}

type AdminCreateCoinvest interface {
	Execute(ctx context.Context, in AdminCreateCoinvestInput) (*coinvest.CoinvestResale, error)
}

type AdminUpdateCoinvest interface {
	Execute(ctx context.Context, in AdminUpdateCoinvestInput) (*coinvest.CoinvestResale, error)
}

type AdminDeleteCoinvest interface {
	Execute(ctx context.Context, coinvestID uuid.UUID) error
}

type ListAuditLogs interface {
	Execute(ctx context.Context, f audit.ListFilter) ([]*audit.Entry, error)
}

type CreateBankAccountInput struct {
	OrganizerID     uuid.UUID
	Label           string
	PayeeName       string
	PayeeINN        string
	PayeeKPP        string
	BankName        string
	BankBIC         string
	BankAccount     string
	BankCorrAccount string
}

type UpdateBankAccountInput struct {
	AccountID       uuid.UUID
	OrganizerID     uuid.UUID // owner check; admin may pass target organizer
	AsAdmin         bool
	Label           string
	PayeeName       string
	PayeeINN        string
	PayeeKPP        string
	BankName        string
	BankBIC         string
	BankAccount     string
	BankCorrAccount string
}

type ListBankAccounts interface {
	Execute(ctx context.Context, organizerID uuid.UUID) ([]*bankaccount.BankAccount, error)
}

type CreateBankAccount interface {
	Execute(ctx context.Context, in CreateBankAccountInput) (*bankaccount.BankAccount, error)
}

type UpdateBankAccount interface {
	Execute(ctx context.Context, in UpdateBankAccountInput) (*bankaccount.BankAccount, error)
}

type DeleteBankAccount interface {
	Execute(ctx context.Context, accountID, organizerID uuid.UUID, asAdmin bool) error
}

type SuggestBanks interface {
	Execute(ctx context.Context, query string) ([]out.BankSuggestion, error)
}

type ListRequiredDocumentTypes interface {
	// lotType empty + activeOnly=false → all (admin). Otherwise filter by lot type.
	Execute(ctx context.Context, lotType string, activeOnly bool) ([]*document.RequiredType, error)
}

type AdminCreateRequiredDocumentTypeInput struct {
	LotType   string
	Code      string
	Title     string
	SortOrder int
}

type AdminCreateRequiredDocumentType interface {
	Execute(ctx context.Context, in AdminCreateRequiredDocumentTypeInput) (*document.RequiredType, error)
}

type AdminUpdateRequiredDocumentTypeInput struct {
	ID        uuid.UUID
	Title     string
	SortOrder int
	Active    bool
}

type AdminUpdateRequiredDocumentType interface {
	Execute(ctx context.Context, in AdminUpdateRequiredDocumentTypeInput) (*document.RequiredType, error)
}

type AdminDeleteRequiredDocumentType interface {
	Execute(ctx context.Context, id uuid.UUID) error
}

type DocumentChecklistItem struct {
	Type      *document.RequiredType
	Documents []*document.File
}

type DocumentChecklist struct {
	Items []*DocumentChecklistItem
	Extra []*document.File // произвольные файлы без типа
}

type ListCoinvestDocuments interface {
	Execute(ctx context.Context, coinvestID, actorID uuid.UUID, role user.Role) (*DocumentChecklist, error)
}

type UploadCoinvestDocumentInput struct {
	CoinvestID             uuid.UUID
	OrganizerID            uuid.UUID
	RequiredDocumentTypeID *uuid.UUID // nil = произвольный файл
	Description            string
	Filename               string
	ContentType            string
	Reader                 io.Reader
	SizeHint               int64 // optional; 0 if unknown
}

type UploadCoinvestDocument interface {
	Execute(ctx context.Context, in UploadCoinvestDocumentInput) (*document.File, error)
}

type DeleteCoinvestDocument interface {
	Execute(ctx context.Context, coinvestID, documentID, organizerID uuid.UUID) error
}

type DocumentFileResult struct {
	File   *document.File
	Reader io.ReadCloser
}

type GetCoinvestDocumentFile interface {
	Execute(ctx context.Context, coinvestID, documentID, actorID uuid.UUID, role user.Role) (*DocumentFileResult, error)
}
