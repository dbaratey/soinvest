// Package contributionlock serializes changes to contributions on their parent lot.
package contributionlock

import (
	"context"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
	"github.com/soinvest/soinvest/backend/internal/domain/contribution"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
)

// Load must run inside a transaction. The first read only locates the parent;
// the second reads the contribution state after obtaining the shared lot lock.
// This order also avoids locking a contribution before its parent lot.
func Load(ctx context.Context, id uuid.UUID, coinvests out.CoinvestRepository, contributions out.ContributionRepository) (*coinvest.CoinvestResale, *contribution.Contribution, error) {
	contrib, err := contributions.FindByID(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	c, err := coinvests.FindByIDForUpdate(ctx, contrib.CoinvestID)
	if err != nil {
		return nil, nil, err
	}
	contrib, err = contributions.FindByID(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	return c, contrib, nil
}
