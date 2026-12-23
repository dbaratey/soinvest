package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/payout"
)

type PayoutRepo struct {
	db *sql.DB
}

func NewPayoutRepo(db *sql.DB) *PayoutRepo {
	return &PayoutRepo{db: db}
}

func (r *PayoutRepo) Create(ctx context.Context, p *payout.Payout) error {
	q := Querier(ctx, r.db)
	_, err := q.ExecContext(ctx, `
		INSERT INTO payouts (id, coinvest_id, user_id, role, principal, profit_share, total, status, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		p.ID, p.CoinvestID, p.UserID, p.Role, p.Principal, p.ProfitShare, p.Total, p.Status, p.CreatedAt, p.UpdatedAt,
	)
	return err
}

func (r *PayoutRepo) Update(ctx context.Context, p *payout.Payout) error {
	q := Querier(ctx, r.db)
	_, err := q.ExecContext(ctx, `
		UPDATE payouts SET status=$2, updated_at=$3 WHERE id=$1`, p.ID, p.Status, p.UpdatedAt)
	return err
}

func (r *PayoutRepo) FindByID(ctx context.Context, id uuid.UUID) (*payout.Payout, error) {
	q := Querier(ctx, r.db)
	row := q.QueryRowContext(ctx, `
		SELECT id, coinvest_id, user_id, role, principal, profit_share, total, status, created_at, updated_at
		FROM payouts WHERE id=$1`, id)
	var p payout.Payout
	err := row.Scan(&p.ID, &p.CoinvestID, &p.UserID, &p.Role, &p.Principal, &p.ProfitShare, &p.Total, &p.Status, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PayoutRepo) ListByCoinvest(ctx context.Context, coinvestID uuid.UUID) ([]*payout.Payout, error) {
	q := Querier(ctx, r.db)
	rows, err := q.QueryContext(ctx, `
		SELECT id, coinvest_id, user_id, role, principal, profit_share, total, status, created_at, updated_at
		FROM payouts WHERE coinvest_id=$1 ORDER BY created_at ASC`, coinvestID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanPayoutRows(rows)
}

func (r *PayoutRepo) ListByUser(ctx context.Context, userID uuid.UUID) ([]*payout.Payout, error) {
	q := Querier(ctx, r.db)
	rows, err := q.QueryContext(ctx, `
		SELECT id, coinvest_id, user_id, role, principal, profit_share, total, status, created_at, updated_at
		FROM payouts WHERE user_id=$1 ORDER BY updated_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanPayoutRows(rows)
}

func (r *PayoutRepo) ListByRole(ctx context.Context, role payout.Role) ([]*payout.Payout, error) {
	q := Querier(ctx, r.db)
	rows, err := q.QueryContext(ctx, `
		SELECT id, coinvest_id, user_id, role, principal, profit_share, total, status, created_at, updated_at
		FROM payouts WHERE role=$1 ORDER BY updated_at DESC`, role)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanPayoutRows(rows)
}

func scanPayoutRows(rows *sql.Rows) ([]*payout.Payout, error) {
	var out []*payout.Payout
	for rows.Next() {
		var p payout.Payout
		if err := rows.Scan(&p.ID, &p.CoinvestID, &p.UserID, &p.Role, &p.Principal, &p.ProfitShare, &p.Total, &p.Status, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, &p)
	}
	return out, rows.Err()
}
