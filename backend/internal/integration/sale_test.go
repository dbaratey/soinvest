package integration_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
	"github.com/soinvest/soinvest/backend/internal/domain/contribution"
	"github.com/soinvest/soinvest/backend/internal/domain/payout"
	"github.com/soinvest/soinvest/backend/internal/domain/user"
	"github.com/soinvest/soinvest/backend/internal/ports/in"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
	"github.com/soinvest/soinvest/backend/internal/usecase/mark_sold"
)

func preparedLot(t *testing.T, s *store) (*coinvest.CoinvestResale, uuid.UUID) {
	t.Helper()
	owner := s.addUser(t, user.RoleOrganizer)
	s.addUser(t, user.RoleClub)
	c := s.addLot(t, owner, coinvest.StatusObjectPrepared)
	purchase, prep := int64(900), int64(100)
	c.ActualPurchasePrice = &purchase
	c.ActualPreparationCost = &prep
	c.FundedConfirmed = 1000
	c.PledgedConfirmed = 1000
	s.saveLot(t, c)
	for _, amount := range []int64{600, 400} {
		x := s.addContribution(t, c, s.addUser(t, user.RoleInvestor), amount, contribution.StatusConfirmed)
		x.RemainderPaid = true
		if err := s.contributions.Update(s.ctx, x); err != nil {
			t.Fatal(err)
		}
	}
	return c, owner
}

func TestSaleLossBreakEvenAndProfit(t *testing.T) {
	for _, tc := range []struct {
		name                                        string
		sale, profit, investorPool, organizer, club int64
		count                                       int
	}{
		{"loss", 900, -100, 0, 0, 0, 2},
		{"break-even", 1000, 0, 0, 0, 0, 2},
		{"profit", 1300, 261, 182, 53, 26, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newStore(t)
			c, owner := preparedLot(t, s)
			uc := mark_sold.New(s.lots, s.contributions, s.payouts, s.users, s.tx, s.clock, s.audit)
			sold, err := uc.Execute(s.ctx, in.MarkSoldInput{CoinvestID: c.ID, OrganizerID: owner, ActualSale: tc.sale})
			if err != nil {
				t.Fatal(err)
			}
			profit, err := sold.ProfitAfterTax()
			if err != nil {
				t.Fatal(err)
			}
			if sold.Status != coinvest.StatusObjectSold || profit != tc.profit || sold.ClubFee != tc.club {
				t.Fatalf("wrong sold result: status=%s profit=%d club=%d", sold.Status, profit, sold.ClubFee)
			}
			rows, err := s.payouts.ListByCoinvest(s.ctx, c.ID)
			if err != nil {
				t.Fatal(err)
			}
			if len(rows) != tc.count {
				t.Fatalf("got %d payouts, want %d", len(rows), tc.count)
			}
			var principal, investors, organizer, club int64
			for _, p := range rows {
				if p.Total < 0 {
					t.Fatalf("negative outgoing payout: %+v", p)
				}
				switch p.Role {
				case payout.RoleInvestor:
					principal += p.Principal
					investors += p.ProfitShare
				case payout.RoleOrganizer:
					organizer += p.Total
				case payout.RoleClub:
					club += p.Total
				}
			}
			if principal != 1000 || investors != tc.investorPool || organizer != tc.organizer || club != tc.club {
				t.Fatalf("principal=%d investorProfit=%d organizer=%d club=%d", principal, investors, organizer, club)
			}
			saved, err := s.lots.FindByID(s.ctx, c.ID)
			if err != nil {
				t.Fatal(err)
			}
			persistedProfit, err := saved.ProfitAfterTax()
			if err != nil || persistedProfit != tc.profit {
				t.Fatalf("deal result not persisted: profit=%d err=%v", persistedProfit, err)
			}
			if tc.profit < 0 {
				var loss int64
				err := s.db.QueryRowContext(s.ctx, `SELECT (meta->>'organizer_loss')::bigint FROM audit_logs WHERE entity_id=$1 AND meta ? 'organizer_loss'`, c.ID).Scan(&loss)
				if err != nil || loss != 100 {
					t.Fatalf("organizer loss not recorded: %d, %v", loss, err)
				}
			}
			if _, err := uc.Execute(s.ctx, in.MarkSoldInput{CoinvestID: c.ID, OrganizerID: owner, ActualSale: tc.sale}); err == nil {
				t.Fatal("sale was recorded twice")
			}
		})
	}
}

func TestConcurrentSaleCreatesOnePayoutSet(t *testing.T) {
	s := newStore(t)
	c, owner := preparedLot(t, s)
	uc := mark_sold.New(s.lots, s.contributions, s.payouts, s.users, s.tx, s.clock, s.audit)
	errs := concurrent(8, func(int) error {
		_, err := uc.Execute(s.ctx, in.MarkSoldInput{CoinvestID: c.ID, OrganizerID: owner, ActualSale: 1300})
		return err
	})
	if successes(errs) != 1 {
		t.Fatalf("sale recorded multiple times: %v", errs)
	}
	rows, err := s.payouts.ListByCoinvest(s.ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 4 {
		t.Fatalf("got %d payouts, want 4", len(rows))
	}
}

type failingPayouts struct {
	out.PayoutRepository
	calls int
}

func (r *failingPayouts) Create(ctx context.Context, p *payout.Payout) error {
	r.calls++
	if r.calls == 2 {
		return errors.New("test payout storage failure")
	}
	return r.PayoutRepository.Create(ctx, p)
}

func TestSaleRollsBackAllPayoutsOnFailure(t *testing.T) {
	s := newStore(t)
	c, owner := preparedLot(t, s)
	uc := mark_sold.New(s.lots, s.contributions, &failingPayouts{PayoutRepository: s.payouts}, s.users, s.tx, s.clock, s.audit)
	if _, err := uc.Execute(s.ctx, in.MarkSoldInput{CoinvestID: c.ID, OrganizerID: owner, ActualSale: 1300}); err == nil {
		t.Fatal("injected failure was ignored")
	}
	rows, err := s.payouts.ListByCoinvest(s.ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatal("partial payouts persisted after failure")
	}
	saved, err := s.lots.FindByID(s.ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Status != coinvest.StatusObjectPrepared || saved.ActualSalePrice != nil {
		t.Fatal("sale persisted after failure")
	}
}
