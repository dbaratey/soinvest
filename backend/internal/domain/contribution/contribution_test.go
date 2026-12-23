package contribution_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain/contribution"
)

func TestDepositAmountOf(t *testing.T) {
	if got := contribution.DepositAmountOf(150_000, 1000); got != 15_000 {
		t.Fatalf("10%% of 150000: %d", got)
	}
	if got := contribution.DepositAmountOf(150_000, 10000); got != 150_000 {
		t.Fatalf("100%% of 150000: %d", got)
	}
	if got := contribution.DepositAmountOf(1, 1000); got != 1 {
		t.Fatalf("min 1 rub: %d", got)
	}
}

func TestNewSplitsDepositAndRemainder(t *testing.T) {
	now := time.Date(2026, 7, 27, 12, 0, 0, 0, time.UTC)
	c, err := contribution.New(uuid.New(), uuid.New(), 150_000, 1000, now)
	if err != nil {
		t.Fatal(err)
	}
	if c.Amount != 150_000 || c.DepositAmount != 15_000 {
		t.Fatalf("amount/deposit: %d/%d", c.Amount, c.DepositAmount)
	}
	if c.RemainderDue() != 135_000 || c.RemainderPaid {
		t.Fatalf("remainder: %d paid=%v", c.RemainderDue(), c.RemainderPaid)
	}
	if err := c.Confirm(now); err != nil {
		t.Fatal(err)
	}
	if c.PaidAmount() != 15_000 {
		t.Fatalf("paid after deposit: %d", c.PaidAmount())
	}
	if err := c.ConfirmRemainder(now); err != nil {
		t.Fatal(err)
	}
	if c.PaidAmount() != 150_000 {
		t.Fatalf("paid after remainder: %d", c.PaidAmount())
	}
}
