package integration_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
	"github.com/soinvest/soinvest/backend/internal/domain/contribution"
	"github.com/soinvest/soinvest/backend/internal/domain/user"
	"github.com/soinvest/soinvest/backend/internal/ports/in"
	"github.com/soinvest/soinvest/backend/internal/usecase/confirm_contribution"
	"github.com/soinvest/soinvest/backend/internal/usecase/confirm_remainder"
	"github.com/soinvest/soinvest/backend/internal/usecase/reject_contribution"
	"github.com/soinvest/soinvest/backend/internal/usecase/request_contribution"
)

func concurrent(n int, fn func(int) error) []error {
	start := make(chan struct{})
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() { defer wg.Done(); <-start; errs[i] = fn(i) }()
	}
	close(start)
	wg.Wait()
	return errs
}

func successes(errs []error) int {
	n := 0
	for _, err := range errs {
		if err == nil {
			n++
		}
	}
	return n
}

func TestConcurrentReservationsRespectFundingTarget(t *testing.T) {
	s := newStore(t)
	owner := s.addUser(t, user.RoleOrganizer)
	investor := s.addUser(t, user.RoleInvestor)
	c := s.addLot(t, owner, coinvest.StatusFunding)
	uc := request_contribution.New(s.lots, s.contributions, s.tx, s.clock, s.audit)
	errs := concurrent(32, func(int) error {
		_, err := uc.Execute(s.ctx, in.RequestContributionInput{CoinvestID: c.ID, InvestorID: investor, Amount: 100})
		return err
	})
	if got := successes(errs); got != 10 {
		t.Fatalf("accepted %d requests, want 10: %v", got, errs)
	}
	for _, err := range errs {
		if err != nil && !errors.Is(err, domain.ErrOverFunding) {
			t.Fatalf("unexpected reservation error: %v", err)
		}
	}
	reserved, err := s.contributions.SumPendingAmount(s.ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reserved != 1000 {
		t.Fatalf("reserved=%d, want 1000", reserved)
	}
	// A failed INSERT must release the transaction and leave capacity available.
	c2 := s.addLot(t, owner, coinvest.StatusFunding)
	if _, err := uc.Execute(s.ctx, in.RequestContributionInput{CoinvestID: c2.ID, InvestorID: uuid.New(), Amount: 1000}); err == nil {
		t.Fatal("invalid investor was accepted")
	}
	if _, err := uc.Execute(s.ctx, in.RequestContributionInput{CoinvestID: c2.ID, InvestorID: investor, Amount: 1000}); err != nil {
		t.Fatalf("rollback did not restore reservation capacity: %v", err)
	}
}

func TestConcurrentDepositConfirmationsKeepAllTotals(t *testing.T) {
	s := newStore(t)
	owner := s.addUser(t, user.RoleOrganizer)
	investor := s.addUser(t, user.RoleInvestor)
	c := s.addLot(t, owner, coinvest.StatusFunding)
	var ids []uuid.UUID
	for range 10 {
		ids = append(ids, s.addContribution(t, c, investor, 100, contribution.StatusPending).ID)
	}
	uc := confirm_contribution.New(s.lots, s.contributions, s.tx, s.clock, s.audit)
	errs := concurrent(len(ids), func(i int) error { _, err := uc.Execute(s.ctx, ids[i], owner); return err })
	if successes(errs) != 10 {
		t.Fatalf("confirmations failed: %v", errs)
	}
	saved, err := s.lots.FindByID(s.ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.PledgedConfirmed != 1000 || saved.FundedConfirmed != 100 || saved.Status != coinvest.StatusDepositCollected {
		t.Fatalf("lost an update: %+v", saved)
	}
	history, err := s.lots.ListStatusHistory(s.ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 1 {
		t.Fatalf("status transition recorded %d times, want 1", len(history))
	}
}

func TestDuplicateDepositAndRemainderAreCountedOnce(t *testing.T) {
	s := newStore(t)
	owner := s.addUser(t, user.RoleOrganizer)
	investor := s.addUser(t, user.RoleInvestor)
	c := s.addLot(t, owner, coinvest.StatusFunding)
	x := s.addContribution(t, c, investor, 500, contribution.StatusPending)
	deposits := confirm_contribution.New(s.lots, s.contributions, s.tx, s.clock, s.audit)
	errs := concurrent(16, func(int) error { _, err := deposits.Execute(s.ctx, x.ID, owner); return err })
	if successes(errs) != 1 {
		t.Fatalf("duplicate deposit confirmations: %v", errs)
	}
	for _, err := range errs {
		if err != nil && !errors.Is(err, domain.ErrInvalidTransition) {
			t.Fatal(err)
		}
	}
	saved, err := s.lots.FindByID(s.ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.PledgedConfirmed != 500 || saved.FundedConfirmed != 50 {
		t.Fatalf("duplicate deposit was counted: %+v", saved)
	}
	saved.Status = coinvest.StatusRemainingFunding
	s.saveLot(t, saved)
	remainders := confirm_remainder.New(s.lots, s.contributions, s.tx, s.clock, s.audit)
	errs = concurrent(16, func(int) error { _, err := remainders.Execute(s.ctx, x.ID, owner); return err })
	if successes(errs) != 1 {
		t.Fatalf("duplicate remainder confirmations: %v", errs)
	}
	for _, err := range errs {
		if err != nil && !errors.Is(err, domain.ErrInvalidTransition) {
			t.Fatal(err)
		}
	}
	saved, err = s.lots.FindByID(s.ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.FundedConfirmed != 500 || saved.PledgedConfirmed != 500 {
		t.Fatalf("duplicate remainder was counted: %+v", saved)
	}
}

func TestConcurrentRemaindersCompleteFundingOnce(t *testing.T) {
	s := newStore(t)
	owner := s.addUser(t, user.RoleOrganizer)
	investor := s.addUser(t, user.RoleInvestor)
	c := s.addLot(t, owner, coinvest.StatusRemainingFunding)
	c.PledgedConfirmed = 1000
	c.FundedConfirmed = 100
	s.saveLot(t, c)
	var ids []uuid.UUID
	for range 10 {
		ids = append(ids, s.addContribution(t, c, investor, 100, contribution.StatusConfirmed).ID)
	}
	uc := confirm_remainder.New(s.lots, s.contributions, s.tx, s.clock, s.audit)
	errs := concurrent(len(ids), func(i int) error { _, err := uc.Execute(s.ctx, ids[i], owner); return err })
	if successes(errs) != 10 {
		t.Fatalf("remainders failed: %v", errs)
	}
	saved, err := s.lots.FindByID(s.ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.FundedConfirmed != 1000 || saved.Status != coinvest.StatusMoneyCollected {
		t.Fatalf("wrong funding total: %+v", saved)
	}
}

func TestConcurrentConfirmAndRejectStayConsistent(t *testing.T) {
	s := newStore(t)
	owner := s.addUser(t, user.RoleOrganizer)
	investor := s.addUser(t, user.RoleInvestor)
	confirm := confirm_contribution.New(s.lots, s.contributions, s.tx, s.clock, s.audit)
	reject := reject_contribution.New(s.lots, s.contributions, s.tx, s.clock, s.audit)
	for range 12 {
		c := s.addLot(t, owner, coinvest.StatusFunding)
		x := s.addContribution(t, c, investor, 500, contribution.StatusPending)
		errs := concurrent(2, func(i int) error {
			if i == 0 {
				_, err := confirm.Execute(s.ctx, x.ID, owner)
				return err
			}
			_, err := reject.Execute(s.ctx, x.ID, owner)
			return err
		})
		if successes(errs) != 1 {
			t.Fatalf("confirm and reject both succeeded or failed: %v", errs)
		}
		saved, err := s.lots.FindByID(s.ctx, c.ID)
		if err != nil {
			t.Fatal(err)
		}
		item, err := s.contributions.FindByID(s.ctx, x.ID)
		if err != nil {
			t.Fatal(err)
		}
		var pledged, cash int64
		if item.Status == contribution.StatusConfirmed {
			pledged = 500
			cash = 50
		} else if item.Status != contribution.StatusRejected {
			t.Fatalf("unexpected state: %s", item.Status)
		}
		if saved.PledgedConfirmed != pledged || saved.FundedConfirmed != cash {
			t.Fatalf("contribution=%s, pledge=%d, cash=%d", item.Status, saved.PledgedConfirmed, saved.FundedConfirmed)
		}
	}
}

func TestLotLockRequiresTransactionAndIsReleasedOnRollback(t *testing.T) {
	s := newStore(t)
	owner := s.addUser(t, user.RoleOrganizer)
	c := s.addLot(t, owner, coinvest.StatusFunding)
	if _, err := s.lots.FindByIDForUpdate(s.ctx, c.ID); err == nil {
		t.Fatal("lock outside transaction was accepted")
	}
	rollback := errors.New("abort")
	err := s.tx.WithinTx(s.ctx, func(ctx context.Context) error {
		locked, err := s.lots.FindByIDForUpdate(ctx, c.ID)
		if err != nil {
			return err
		}
		locked.FundedConfirmed = 99
		if err := s.lots.Update(ctx, locked); err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatal(err)
	}
	saved, err := s.lots.FindByID(s.ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.FundedConfirmed != 0 {
		t.Fatal("rolled-back update persisted")
	}
	if err := s.tx.WithinTx(s.ctx, func(ctx context.Context) error { _, err := s.lots.FindByIDForUpdate(ctx, c.ID); return err }); err != nil {
		t.Fatalf("lock was not released: %v", err)
	}
}
