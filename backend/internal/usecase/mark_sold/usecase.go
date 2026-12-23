package mark_sold

import (
	"context"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/audit"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
	"github.com/soinvest/soinvest/backend/internal/domain/payout"
	"github.com/soinvest/soinvest/backend/internal/domain/user"
	"github.com/soinvest/soinvest/backend/internal/ports/in"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
	"github.com/soinvest/soinvest/backend/internal/usecase/auditrec"
)

type UseCase struct {
	coinvests     out.CoinvestRepository
	contributions out.ContributionRepository
	payouts       out.PayoutRepository
	users         out.UserRepository
	tx            out.TxManager
	clock         out.Clock
	audit         *auditrec.Recorder
}

func New(
	coinvests out.CoinvestRepository,
	contributions out.ContributionRepository,
	payouts out.PayoutRepository,
	users out.UserRepository,
	tx out.TxManager,
	clock out.Clock,
	audit *auditrec.Recorder,
) *UseCase {
	return &UseCase{
		coinvests: coinvests, contributions: contributions, payouts: payouts, users: users,
		tx: tx, clock: clock, audit: audit,
	}
}

func (uc *UseCase) Execute(ctx context.Context, input in.MarkSoldInput) (*coinvest.CoinvestResale, error) {
	var result *coinvest.CoinvestResale
	err := uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		c, err := uc.coinvests.FindByIDForUpdate(ctx, input.CoinvestID)
		if err != nil {
			return err
		}
		if c.OrganizerID != input.OrganizerID {
			return domain.ErrForbidden
		}
		from := string(c.Status)
		now := uc.clock.Now().UTC()
		if err := c.MarkSold(input.ActualSale, now); err != nil {
			return err
		}
		profit, err := c.ProfitAfterTax()
		if err != nil {
			return err
		}

		confirmed, err := uc.contributions.ListConfirmedByCoinvest(ctx, c.ID)
		if err != nil {
			return err
		}
		var totalContrib int64
		for _, contrib := range confirmed {
			totalContrib += contrib.Amount
		}
		investorPool, organizerAmount, clubAmount := coinvest.SplitProfit(profit, c.InvestorShareBps)
		c.ClubFee = clubAmount

		var clubUserID uuid.UUID
		if clubAmount > 0 {
			clubs, err := uc.users.ListByRole(ctx, user.RoleClub)
			if err != nil {
				return err
			}
			if len(clubs) == 0 {
				return domain.Invalid("в системе нет пользователя с ролью клуба — нельзя зафиксировать долю клуба")
			}
			clubUserID = clubs[0].ID
		}

		distributed := int64(0)
		for i, contrib := range confirmed {
			var share int64
			if totalContrib > 0 && investorPool > 0 {
				if i == len(confirmed)-1 {
					share = investorPool - distributed
				} else {
					share = investorPool * contrib.Amount / totalContrib
					distributed += share
				}
			}
			p, err := payout.New(c.ID, contrib.InvestorID, payout.RoleInvestor, contrib.Amount, share, now)
			if err != nil {
				return err
			}
			if err := uc.payouts.Create(ctx, p); err != nil {
				return err
			}
			uc.audit.Write(ctx, audit.ActionPayoutStatus, audit.EntityPayout, auditrec.ID(p.ID), true, map[string]any{
				"from": "", "to": string(p.Status), "coinvest_id": c.ID.String(),
				"role": string(p.Role), "total": p.Total, "created": true,
			})
		}
		// Losses stay in the actual deal result; a payout is only an outgoing payment.
		if organizerAmount > 0 {
			orgPayout, err := payout.New(c.ID, c.OrganizerID, payout.RoleOrganizer, 0, organizerAmount, now)
			if err != nil {
				return err
			}
			if err := uc.payouts.Create(ctx, orgPayout); err != nil {
				return err
			}
			uc.audit.Write(ctx, audit.ActionPayoutStatus, audit.EntityPayout, auditrec.ID(orgPayout.ID), true, map[string]any{
				"from": "", "to": string(orgPayout.Status), "coinvest_id": c.ID.String(),
				"role": string(orgPayout.Role), "total": orgPayout.Total, "created": true,
			})
		}

		if clubAmount > 0 {
			clubPayout, err := payout.New(c.ID, clubUserID, payout.RoleClub, 0, clubAmount, now)
			if err != nil {
				return err
			}
			if err := uc.payouts.Create(ctx, clubPayout); err != nil {
				return err
			}
			uc.audit.Write(ctx, audit.ActionPayoutStatus, audit.EntityPayout, auditrec.ID(clubPayout.ID), true, map[string]any{
				"from": "", "to": string(clubPayout.Status), "coinvest_id": c.ID.String(),
				"role": string(clubPayout.Role), "total": clubPayout.Total, "created": true,
			})
		}

		if err := uc.coinvests.Update(ctx, c); err != nil {
			return err
		}
		if err := uc.coinvests.AddStatusHistory(ctx, &coinvest.StatusHistoryEntry{
			ID: uuid.New(), CoinvestID: c.ID, Status: c.Status, Note: "Объект продан, выплаты рассчитаны", CreatedAt: now,
		}); err != nil {
			return err
		}
		uc.audit.Status(ctx, audit.ActionCoinvestStatus, audit.EntityCoinvest, c.ID, from, string(c.Status), map[string]any{
			"lot_number": c.LotNumber, "actual_sale": input.ActualSale, "profit": profit, "club_fee": clubAmount, "organizer_loss": max(-organizerAmount, 0),
		})
		result = c
		return nil
	})
	return result, err
}
