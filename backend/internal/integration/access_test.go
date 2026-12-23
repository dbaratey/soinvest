package integration_test

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/adapters/auth"
	httpapi "github.com/soinvest/soinvest/backend/internal/adapters/http"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
	"github.com/soinvest/soinvest/backend/internal/domain/contribution"
	"github.com/soinvest/soinvest/backend/internal/domain/payout"
	"github.com/soinvest/soinvest/backend/internal/domain/user"
	"github.com/soinvest/soinvest/backend/internal/usecase/get_coinvest"
	"github.com/soinvest/soinvest/backend/internal/usecase/get_profile"
	"github.com/soinvest/soinvest/backend/internal/usecase/get_timeline"
	"github.com/soinvest/soinvest/backend/internal/usecase/list_contributions"
	"github.com/soinvest/soinvest/backend/internal/usecase/list_payouts"
)

func TestHTTPReadAccessAndFinancialPrivacy(t *testing.T) {
	s := newStore(t)
	owner := s.addUser(t, user.RoleOrganizer)
	otherOrganizer := s.addUser(t, user.RoleOrganizer)
	investor := s.addUser(t, user.RoleInvestor)
	otherInvestor := s.addUser(t, user.RoleInvestor)
	outsider := s.addUser(t, user.RoleInvestor)
	club := s.addUser(t, user.RoleClub)
	c := s.addLot(t, owner, coinvest.StatusFunding)
	s.addContribution(t, c, investor, 200, contribution.StatusPending)
	s.addContribution(t, c, otherInvestor, 300, contribution.StatusPending)
	for _, id := range []uuid.UUID{investor, otherInvestor, owner} {
		role := payout.RoleInvestor
		if id == owner {
			role = payout.RoleOrganizer
		}
		p, err := payout.New(c.ID, id, role, 0, 100, s.clock.Now())
		if err != nil {
			t.Fatal(err)
		}
		if err := s.payouts.Create(s.ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	tokens := auth.NewJWTService("integration-test-secret", time.Hour)
	h := &httpapi.Handlers{Log: slog.New(slog.NewTextHandler(io.Discard, nil)), GetProfile: get_profile.New(s.users), GetCoinvest: get_coinvest.New(s.lots, s.contributions), GetTimeline: get_timeline.New(s.lots, s.contributions), ListContributions: list_contributions.New(s.lots, s.contributions), ListPayouts: list_payouts.New(s.lots, s.contributions, s.payouts)}
	router := httpapi.NewRouter(h, tokens)
	stages := []struct {
		status          coinvest.Status
		public, history bool
	}{
		{coinvest.StatusObjectFound, false, false}, {coinvest.StatusPendingClubReview, false, false},
		{coinvest.StatusRejected, false, false}, {coinvest.StatusWithdrawn, false, false},
		{coinvest.StatusFunding, true, true}, {coinvest.StatusRemainingFunding, true, true},
		{coinvest.StatusDepositCollected, false, true}, {coinvest.StatusMoneyCollected, false, true},
		{coinvest.StatusObjectPurchased, false, true}, {coinvest.StatusObjectPrepared, false, true},
		{coinvest.StatusObjectSold, false, true}, {coinvest.StatusAuctionLost, false, true},
	}
	for _, stage := range stages {
		c.Status = stage.status
		s.saveLot(t, c)
		actors := []struct {
			name    string
			id      uuid.UUID
			role    user.Role
			allowed bool
		}{
			{"owner", owner, user.RoleOrganizer, true}, {"other-organizer", otherOrganizer, user.RoleOrganizer, false},
			{"club", club, user.RoleClub, true}, {"investor", investor, user.RoleInvestor, stage.history},
			{"outsider", outsider, user.RoleInvestor, stage.public},
		}
		for _, actor := range actors {
			for _, suffix := range []string{"", "/timeline", "/contributions", "/payouts"} {
				t.Run(fmt.Sprintf("%s/%s%s", stage.status, actor.name, suffix), func(t *testing.T) {
					req := httptest.NewRequest(http.MethodGet, "/coinvests/"+c.ID.String()+suffix, nil)
					token, err := tokens.Issue(actor.id, actor.role, "test@local")
					if err != nil {
						t.Fatal(err)
					}
					req.Header.Set("Authorization", "Bearer "+token)
					w := httptest.NewRecorder()
					router.ServeHTTP(w, req)
					expected := http.StatusForbidden
					if actor.allowed {
						expected = http.StatusOK
					}
					if w.Code != expected {
						t.Fatalf("status=%d, want=%d: %s", w.Code, expected, w.Body.String())
					}
					if !actor.allowed {
						return
					}
					if suffix == "" && stage.status == coinvest.StatusFunding {
						var details struct {
							Available int64 `json:"available_to_apply"`
						}
						if err := json.Unmarshal(w.Body.Bytes(), &details); err != nil {
							t.Fatal(err)
						}
						if details.Available != 500 {
							t.Fatalf("available=%d, want 500 including all reservations", details.Available)
						}
					}
					if suffix != "/contributions" && suffix != "/payouts" {
						return
					}
					var rows []map[string]any
					if err := json.Unmarshal(w.Body.Bytes(), &rows); err != nil {
						t.Fatal(err)
					}
					if actor.role == user.RoleInvestor {
						want := 1
						if actor.id == outsider {
							want = 0
						}
						if len(rows) != want {
							t.Fatalf("got %d financial records, want %d", len(rows), want)
						}
						key := "investor_id"
						if suffix == "/payouts" {
							key = "user_id"
						}
						for _, row := range rows {
							if row[key] != actor.id.String() {
								t.Fatalf("another user's record leaked: %v", row)
							}
						}
					} else {
						want := 2
						if suffix == "/payouts" {
							want = 3
						}
						if len(rows) != want {
							t.Fatalf("got %d records, want %d for owner/club", len(rows), want)
						}
					}
				})
			}
		}
	}
	for _, suffix := range []string{"", "/timeline", "/contributions", "/payouts"} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/coinvests/"+c.ID.String()+suffix, nil))
		if w.Code != http.StatusUnauthorized {
			t.Errorf("anonymous %s: got %d", suffix, w.Code)
		}
	}
}
