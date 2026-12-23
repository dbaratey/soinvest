package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/contribution"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
)

type ContributionRepo struct {
	db *sql.DB
}

func NewContributionRepo(db *sql.DB) *ContributionRepo {
	return &ContributionRepo{db: db}
}

func (r *ContributionRepo) Create(ctx context.Context, c *contribution.Contribution) error {
	q := Querier(ctx, r.db)
	_, err := q.ExecContext(ctx, `
		INSERT INTO contributions (id, coinvest_id, investor_id, amount, deposit_amount, remainder_paid, status, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		c.ID, c.CoinvestID, c.InvestorID, c.Amount, c.DepositAmount, c.RemainderPaid, c.Status, c.CreatedAt, c.UpdatedAt,
	)
	return err
}

func (r *ContributionRepo) Update(ctx context.Context, c *contribution.Contribution) error {
	q := Querier(ctx, r.db)
	_, err := q.ExecContext(ctx, `
		UPDATE contributions SET status=$2, remainder_paid=$3, updated_at=$4 WHERE id=$1`,
		c.ID, c.Status, c.RemainderPaid, c.UpdatedAt,
	)
	return err
}

func (r *ContributionRepo) FindByID(ctx context.Context, id uuid.UUID) (*contribution.Contribution, error) {
	q := Querier(ctx, r.db)
	row := q.QueryRowContext(ctx, `
		SELECT id, coinvest_id, investor_id, amount, deposit_amount, remainder_paid, status, created_at, updated_at
		FROM contributions WHERE id=$1`, id)
	return scanContribution(row)
}

func (r *ContributionRepo) ListByCoinvest(ctx context.Context, coinvestID uuid.UUID) ([]*contribution.Contribution, error) {
	q := Querier(ctx, r.db)
	rows, err := q.QueryContext(ctx, `
		SELECT id, coinvest_id, investor_id, amount, deposit_amount, remainder_paid, status, created_at, updated_at
		FROM contributions WHERE coinvest_id=$1 ORDER BY created_at ASC`, coinvestID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanContributionRows(rows)
}

func (r *ContributionRepo) ListByInvestor(ctx context.Context, investorID uuid.UUID) ([]*contribution.Contribution, error) {
	q := Querier(ctx, r.db)
	rows, err := q.QueryContext(ctx, `
		SELECT id, coinvest_id, investor_id, amount, deposit_amount, remainder_paid, status, created_at, updated_at
		FROM contributions WHERE investor_id=$1 ORDER BY created_at DESC`, investorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanContributionRows(rows)
}

func (r *ContributionRepo) ListConfirmedByCoinvest(ctx context.Context, coinvestID uuid.UUID) ([]*contribution.Contribution, error) {
	q := Querier(ctx, r.db)
	rows, err := q.QueryContext(ctx, `
		SELECT id, coinvest_id, investor_id, amount, deposit_amount, remainder_paid, status, created_at, updated_at
		FROM contributions WHERE coinvest_id=$1 AND status='confirmed' ORDER BY created_at ASC`, coinvestID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanContributionRows(rows)
}

func (r *ContributionRepo) CountPendingByCoinvestIDs(ctx context.Context, coinvestIDs []uuid.UUID) (map[uuid.UUID]out.ContributionPendingSummary, error) {
	result := make(map[uuid.UUID]out.ContributionPendingSummary, len(coinvestIDs))
	if len(coinvestIDs) == 0 {
		return result, nil
	}
	args := make([]any, len(coinvestIDs))
	ph := make([]string, len(coinvestIDs))
	for i, id := range coinvestIDs {
		args[i] = id
		ph[i] = fmt.Sprintf("$%d", i+1)
	}
	q := Querier(ctx, r.db)
	rows, err := q.QueryContext(ctx, `
		SELECT coinvest_id,
			COUNT(*) FILTER (WHERE status = 'pending')::int,
			COALESCE(SUM(amount) FILTER (WHERE status = 'pending'), 0),
			COUNT(*) FILTER (WHERE status = 'refund_pending')::int,
			COALESCE(SUM(CASE WHEN remainder_paid THEN amount ELSE deposit_amount END) FILTER (WHERE status = 'refund_pending'), 0)
		FROM contributions
		WHERE coinvest_id IN (`+strings.Join(ph, ",")+`)
			AND status IN ('pending', 'refund_pending')
		GROUP BY coinvest_id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id uuid.UUID
		var s out.ContributionPendingSummary
		if err := rows.Scan(&id, &s.Count, &s.Amount, &s.RefundCount, &s.RefundAmount); err != nil {
			return nil, err
		}
		result[id] = s
	}
	return result, rows.Err()
}

func (r *ContributionRepo) SumPendingAmount(ctx context.Context, coinvestID uuid.UUID) (int64, error) {
	var sum sql.NullInt64
	err := Querier(ctx, r.db).QueryRowContext(ctx, `
		SELECT COALESCE(SUM(amount), 0)
		FROM contributions
		WHERE coinvest_id=$1 AND status='pending'`, coinvestID).Scan(&sum)
	if err != nil {
		return 0, err
	}
	if !sum.Valid {
		return 0, nil
	}
	return sum.Int64, nil
}

func (r *ContributionRepo) HasByCoinvestAndInvestor(ctx context.Context, coinvestID, investorID uuid.UUID) (bool, error) {
	var found bool
	err := Querier(ctx, r.db).QueryRowContext(ctx, `
		SELECT EXISTS (SELECT 1 FROM contributions WHERE coinvest_id=$1 AND investor_id=$2)`,
		coinvestID, investorID).Scan(&found)
	return found, err
}

func scanContribution(row *sql.Row) (*contribution.Contribution, error) {
	var c contribution.Contribution
	err := row.Scan(&c.ID, &c.CoinvestID, &c.InvestorID, &c.Amount, &c.DepositAmount, &c.RemainderPaid, &c.Status, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func scanContributionRows(rows *sql.Rows) ([]*contribution.Contribution, error) {
	var out []*contribution.Contribution
	for rows.Next() {
		var c contribution.Contribution
		if err := rows.Scan(&c.ID, &c.CoinvestID, &c.InvestorID, &c.Amount, &c.DepositAmount, &c.RemainderPaid, &c.Status, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, &c)
	}
	return out, rows.Err()
}
