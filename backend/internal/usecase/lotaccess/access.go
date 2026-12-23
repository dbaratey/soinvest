// Package lotaccess defines the shared read policy for lots and their history.
package lotaccess

import (
	"context"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
	"github.com/soinvest/soinvest/backend/internal/domain/user"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
)

func Check(ctx context.Context, c *coinvest.CoinvestResale, actorID uuid.UUID, role user.Role, contributions out.ContributionRepository) error {
	if actorID == uuid.Nil {
		return domain.ErrUnauthorized
	}
	switch role {
	case user.RoleClub, user.RoleAdmin:
		return nil
	case user.RoleOrganizer:
		if c.OrganizerID == actorID {
			return nil
		}
	case user.RoleInvestor:
		if c.Status.VisibleToInvestors() {
			return nil
		}
		// Investors keep access to their own investment history after funding ends.
		// Drafts, rejected lots and unknown states stay private even with legacy contributions.
		switch c.Status {
		case coinvest.StatusDepositCollected, coinvest.StatusMoneyCollected, coinvest.StatusObjectPurchased,
			coinvest.StatusObjectPrepared, coinvest.StatusObjectSold, coinvest.StatusAuctionLost:
		default:
			return domain.ErrForbidden
		}
		found, err := contributions.HasByCoinvestAndInvestor(ctx, c.ID, actorID)
		if err != nil {
			return err
		}
		if found {
			return nil
		}
	}
	return domain.ErrForbidden
}
