package integration_test

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/adapters/postgres"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
	"github.com/soinvest/soinvest/backend/internal/domain/contribution"
	"github.com/soinvest/soinvest/backend/internal/domain/user"
	"github.com/soinvest/soinvest/backend/internal/usecase/auditrec"
)

type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time { return c.now }

type store struct {
	ctx           context.Context
	db            *sql.DB
	lots          *postgres.CoinvestRepo
	contributions *postgres.ContributionRepo
	payouts       *postgres.PayoutRepo
	users         *postgres.UserRepo
	tx            *postgres.TxManager
	clock         fixedClock
	audit         *auditrec.Recorder
}

// Every test creates and drops its own database. The supplied URL needs CREATEDB;
// no tables in the database referenced by the URL are modified.
func newStore(t *testing.T) *store {
	t.Helper()
	dsn := os.Getenv("SOINVEST_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set SOINVEST_TEST_DATABASE_URL to run PostgreSQL integration tests (requires CREATEDB)")
	}
	u, err := url.Parse(dsn)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") {
		t.Fatal("SOINVEST_TEST_DATABASE_URL must be a PostgreSQL URL")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	admin, err := postgres.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	name := "soinvest_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := admin.ExecContext(ctx, `CREATE DATABASE "`+name+`"`); err != nil {
		admin.Close()
		t.Fatal(err)
	}
	var db *sql.DB
	t.Cleanup(func() {
		if db != nil {
			db.Close()
		}
		cleanupCtx, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if _, err := admin.ExecContext(cleanupCtx, `DROP DATABASE "`+name+`" WITH (FORCE)`); err != nil {
			t.Errorf("drop test database: %v", err)
		}
		admin.Close()
	})
	u.Path = "/" + name
	migrations, err := filepath.Abs("../../migrations")
	if err != nil {
		t.Fatal(err)
	}
	if err := postgres.RunMigrations(u.String(), migrations); err != nil {
		t.Fatal(err)
	}
	db, err = postgres.Open(u.String())
	if err != nil {
		t.Fatal(err)
	}
	s := &store{ctx: ctx, db: db, lots: postgres.NewCoinvestRepo(db), contributions: postgres.NewContributionRepo(db), payouts: postgres.NewPayoutRepo(db), users: postgres.NewUserRepo(db), tx: postgres.NewTxManager(db), clock: fixedClock{time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)}}
	s.audit = auditrec.New(postgres.NewAuditRepo(db), s.clock, slog.New(slog.NewTextHandler(io.Discard, nil)))
	return s
}

func (s *store) addUser(t *testing.T, role user.Role) uuid.UUID {
	t.Helper()
	id := uuid.New()
	u := &user.User{ID: id, Email: id.String() + "@test.local", PasswordHash: "test-only", Name: fmt.Sprint(role), Role: role, ApprovalStatus: user.ApprovalApproved, CreatedAt: s.clock.Now()}
	if err := s.users.Create(s.ctx, u); err != nil {
		t.Fatal(err)
	}
	return id
}

func (s *store) addLot(t *testing.T, organizer uuid.UUID, status coinvest.Status) *coinvest.CoinvestResale {
	t.Helper()
	now := s.clock.Now()
	c := &coinvest.CoinvestResale{ID: uuid.New(), OrganizerID: organizer, LotNumber: uuid.NewString(), LotType: coinvest.LotTypeApartment, Location: "Москва", ObjectName: "Тестовый объект", AuctionURL: "https://example.test/lot", AnalysisNote: "Тест", PurchasePrice: 900, ExpectedSalePrice: 1300, PreparationCost: 100, MinContribution: 100, ExpectedSaleAt: now.AddDate(0, 1, 0), FundingEndsAt: now.AddDate(0, 0, 1), AuctionAt: now.AddDate(0, 0, 2), ExpectedDays: 31, TaxMode: coinvest.TaxModeDR13, InvestorShareBps: 7000, OrganizerShareBps: 2000, DepositShareBps: 1000, FundingTarget: 1000, Status: status, CreatedAt: now, UpdatedAt: now}
	if err := s.lots.Create(s.ctx, c); err != nil {
		t.Fatal(err)
	}
	return c
}

func (s *store) addContribution(t *testing.T, c *coinvest.CoinvestResale, investor uuid.UUID, amount int64, status contribution.Status) *contribution.Contribution {
	t.Helper()
	x, err := contribution.New(c.ID, investor, amount, c.DepositShareBps, s.clock.Now())
	if err != nil {
		t.Fatal(err)
	}
	x.Status = status
	if err := s.contributions.Create(s.ctx, x); err != nil {
		t.Fatal(err)
	}
	return x
}

func (s *store) saveLot(t *testing.T, c *coinvest.CoinvestResale) {
	t.Helper()
	if err := s.lots.Update(s.ctx, c); err != nil {
		t.Fatal(err)
	}
}
