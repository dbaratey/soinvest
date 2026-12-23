package payout_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain/payout"
)

func TestMarkSentInvestorAwaitsReceipt(t *testing.T) {
	now := time.Now().UTC()
	p, err := payout.New(uuid.New(), uuid.New(), payout.RoleInvestor, 100, 10, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.MarkSent(now); err != nil {
		t.Fatal(err)
	}
	if p.Status != payout.StatusAwaitingReceipt {
		t.Fatalf("want awaiting_receipt, got %s", p.Status)
	}
	if err := p.ConfirmReceipt(now); err != nil {
		t.Fatal(err)
	}
	if p.Status != payout.StatusPaid {
		t.Fatalf("want paid, got %s", p.Status)
	}
}

func TestMarkSentClubAwaitsReceipt(t *testing.T) {
	now := time.Now().UTC()
	p, err := payout.New(uuid.New(), uuid.New(), payout.RoleClub, 0, 100_000, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.MarkSent(now); err != nil {
		t.Fatal(err)
	}
	if p.Status != payout.StatusAwaitingReceipt {
		t.Fatalf("want awaiting_receipt, got %s", p.Status)
	}
}

func TestMarkSentOrganizerPaidImmediately(t *testing.T) {
	now := time.Now().UTC()
	p, err := payout.New(uuid.New(), uuid.New(), payout.RoleOrganizer, 0, 50, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.MarkSent(now); err != nil {
		t.Fatal(err)
	}
	if p.Status != payout.StatusPaid {
		t.Fatalf("want paid for organizer, got %s", p.Status)
	}
}
