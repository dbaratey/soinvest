package lotaccess

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
	"github.com/soinvest/soinvest/backend/internal/domain/user"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
)

type participation struct {
	out.ContributionRepository
	found bool
	err   error
}

func (p participation) HasByCoinvestAndInvestor(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return p.found, p.err
}

func TestLotReadPolicy(t *testing.T) {
	owner, other := uuid.New(), uuid.New()
	for _, tc := range []struct {
		name         string
		status       coinvest.Status
		actor        uuid.UUID
		role         user.Role
		participates bool
		want         error
	}{
		{"owner-draft", coinvest.StatusObjectFound, owner, user.RoleOrganizer, false, nil},
		{"other-organizer", coinvest.StatusFunding, other, user.RoleOrganizer, false, domain.ErrForbidden},
		{"club-draft", coinvest.StatusObjectFound, other, user.RoleClub, false, nil},
		{"admin-draft", coinvest.StatusObjectFound, other, user.RoleAdmin, false, nil},
		{"investor-open", coinvest.StatusFunding, other, user.RoleInvestor, false, nil},
		{"investor-remainder", coinvest.StatusRemainingFunding, other, user.RoleInvestor, false, nil},
		{"investor-draft", coinvest.StatusObjectFound, other, user.RoleInvestor, true, domain.ErrForbidden},
		{"investor-review", coinvest.StatusPendingClubReview, other, user.RoleInvestor, true, domain.ErrForbidden},
		{"investor-rejected", coinvest.StatusRejected, other, user.RoleInvestor, true, domain.ErrForbidden},
		{"investor-history", coinvest.StatusObjectSold, other, user.RoleInvestor, true, nil},
		{"investor-refund", coinvest.StatusAuctionLost, other, user.RoleInvestor, true, nil},
		{"investor-unrelated-archive", coinvest.StatusObjectSold, other, user.RoleInvestor, false, domain.ErrForbidden},
		{"wrong-active-role", coinvest.StatusObjectFound, owner, user.RoleInvestor, false, domain.ErrForbidden},
		{"anonymous-staff", coinvest.StatusFunding, uuid.Nil, user.RoleClub, false, domain.ErrUnauthorized},
		{"unknown-role", coinvest.StatusFunding, owner, user.Role("unknown"), false, domain.ErrForbidden},
		{"unknown-stage", coinvest.Status("unknown"), other, user.RoleInvestor, true, domain.ErrForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lot := &coinvest.CoinvestResale{ID: uuid.New(), OrganizerID: owner, Status: tc.status}
			if err := Check(context.Background(), lot, tc.actor, tc.role, participation{found: tc.participates}); !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestParticipationLookupFailureDoesNotGrantAccess(t *testing.T) {
	failure := errors.New("database unavailable")
	lot := &coinvest.CoinvestResale{ID: uuid.New(), Status: coinvest.StatusObjectSold}
	if err := Check(context.Background(), lot, uuid.New(), user.RoleInvestor, participation{err: failure}); !errors.Is(err, failure) {
		t.Fatalf("lookup error was ignored: %v", err)
	}
}
