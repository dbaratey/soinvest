package out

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
)

type Clock interface {
	Now() time.Time
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash, password string) error
}

type TokenService interface {
	Issue(userID uuid.UUID, role user.Role, email string) (string, error)
	Parse(token string) (userID uuid.UUID, role user.Role, email string, err error)
}

type TxManager interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type UserRepository interface {
	Create(ctx context.Context, u *user.User) error
	Update(ctx context.Context, u *user.User) error
	Delete(ctx context.Context, id uuid.UUID) error
	FindByEmail(ctx context.Context, email string) (*user.User, error)
	FindByID(ctx context.Context, id uuid.UUID) (*user.User, error)
	ListByApprovalStatus(ctx context.Context, status user.ApprovalStatus) ([]*user.User, error)
	ListByRole(ctx context.Context, role user.Role) ([]*user.User, error)
	ListAll(ctx context.Context) ([]*user.User, error)
}

type CoinvestRepository interface {
	Create(ctx context.Context, c *coinvest.CoinvestResale) error
	Update(ctx context.Context, c *coinvest.CoinvestResale) error
	Delete(ctx context.Context, id uuid.UUID) error
	FindByID(ctx context.Context, id uuid.UUID) (*coinvest.CoinvestResale, error)
	// FindByIDForUpdate locks the lot until the current transaction completes.
	// All changes to lot totals and contribution reservations must hold this lock.
	FindByIDForUpdate(ctx context.Context, id uuid.UUID) (*coinvest.CoinvestResale, error)
	ListByOrganizer(ctx context.Context, organizerID uuid.UUID, archived bool) ([]*coinvest.CoinvestResale, error)
	ListVisibleToInvestors(ctx context.Context) ([]*coinvest.CoinvestResale, error)
	ListByStatus(ctx context.Context, status coinvest.Status) ([]*coinvest.CoinvestResale, error)
	ListAll(ctx context.Context) ([]*coinvest.CoinvestResale, error)
	ListForClub(ctx context.Context, archived bool) ([]*coinvest.CoinvestResale, error)
	ListSoldByOrganizer(ctx context.Context, organizerID uuid.UUID) ([]*coinvest.CoinvestResale, error)
	ListWithActualsByOrganizer(ctx context.Context, organizerID uuid.UUID) ([]*coinvest.CoinvestResale, error)
	AddStatusHistory(ctx context.Context, entry *coinvest.StatusHistoryEntry) error
	ListStatusHistory(ctx context.Context, coinvestID uuid.UUID) ([]*coinvest.StatusHistoryEntry, error)
}

type ContributionRepository interface {
	Create(ctx context.Context, c *contribution.Contribution) error
	Update(ctx context.Context, c *contribution.Contribution) error
	FindByID(ctx context.Context, id uuid.UUID) (*contribution.Contribution, error)
	ListByCoinvest(ctx context.Context, coinvestID uuid.UUID) ([]*contribution.Contribution, error)
	ListByInvestor(ctx context.Context, investorID uuid.UUID) ([]*contribution.Contribution, error)
	ListConfirmedByCoinvest(ctx context.Context, coinvestID uuid.UUID) ([]*contribution.Contribution, error)
	// CountPendingByCoinvestIDs returns pending application count/amount per lot.
	CountPendingByCoinvestIDs(ctx context.Context, coinvestIDs []uuid.UUID) (map[uuid.UUID]ContributionPendingSummary, error)
	SumPendingAmount(ctx context.Context, coinvestID uuid.UUID) (int64, error)
	HasByCoinvestAndInvestor(ctx context.Context, coinvestID, investorID uuid.UUID) (bool, error)
}

type ContributionPendingSummary struct {
	Count        int
	Amount       int64
	RefundCount  int
	RefundAmount int64
}

type PayoutRepository interface {
	Create(ctx context.Context, p *payout.Payout) error
	Update(ctx context.Context, p *payout.Payout) error
	FindByID(ctx context.Context, id uuid.UUID) (*payout.Payout, error)
	ListByCoinvest(ctx context.Context, coinvestID uuid.UUID) ([]*payout.Payout, error)
	ListByUser(ctx context.Context, userID uuid.UUID) ([]*payout.Payout, error)
	ListByRole(ctx context.Context, role payout.Role) ([]*payout.Payout, error)
}

type BankAccountRepository interface {
	Create(ctx context.Context, a *bankaccount.BankAccount) error
	Update(ctx context.Context, a *bankaccount.BankAccount) error
	Delete(ctx context.Context, id uuid.UUID) error
	FindByID(ctx context.Context, id uuid.UUID) (*bankaccount.BankAccount, error)
	ListByOrganizer(ctx context.Context, organizerID uuid.UUID) ([]*bankaccount.BankAccount, error)
}

type BankSuggestion struct {
	BIC                  string
	Name                 string
	CorrespondentAccount string
}

type BankSuggest interface {
	Suggest(ctx context.Context, query string) ([]BankSuggestion, error)
}

type AuditRepository interface {
	Append(ctx context.Context, e *audit.Entry) error
	List(ctx context.Context, f audit.ListFilter) ([]*audit.Entry, error)
}

type RequiredDocumentTypeRepository interface {
	Create(ctx context.Context, t *document.RequiredType) error
	Update(ctx context.Context, t *document.RequiredType) error
	Delete(ctx context.Context, id uuid.UUID) error
	FindByID(ctx context.Context, id uuid.UUID) (*document.RequiredType, error)
	ListByLotType(ctx context.Context, lotType coinvest.LotType, activeOnly bool) ([]*document.RequiredType, error)
	ListAll(ctx context.Context) ([]*document.RequiredType, error)
}

type DocumentRepository interface {
	Create(ctx context.Context, f *document.File) error
	Delete(ctx context.Context, id uuid.UUID) error
	FindByID(ctx context.Context, id uuid.UUID) (*document.File, error)
	ListByCoinvest(ctx context.Context, coinvestID uuid.UUID) ([]*document.File, error)
	// DetachType clears type link so uploaded files remain as extra attachments.
	DetachType(ctx context.Context, typeID uuid.UUID, fallbackDescription string) error
}

type FileStorage interface {
	Save(coinvestID, folderID uuid.UUID, filename string, r io.Reader) (storageKey string, size int64, err error)
	Open(storageKey string) (io.ReadCloser, error)
	Delete(storageKey string) error
}
