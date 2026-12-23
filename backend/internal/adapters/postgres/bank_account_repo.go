package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/bankaccount"
)

type BankAccountRepo struct {
	db *sql.DB
}

func NewBankAccountRepo(db *sql.DB) *BankAccountRepo {
	return &BankAccountRepo{db: db}
}

const bankAccountCols = `
	id, organizer_id, label,
	payee_name, payee_inn, payee_kpp, bank_name, bank_bic, bank_account, bank_corr_account,
	created_at, updated_at`

func (r *BankAccountRepo) Create(ctx context.Context, a *bankaccount.BankAccount) error {
	q := Querier(ctx, r.db)
	_, err := q.ExecContext(ctx, `
		INSERT INTO organizer_bank_accounts (
			id, organizer_id, label,
			payee_name, payee_inn, payee_kpp, bank_name, bank_bic, bank_account, bank_corr_account,
			created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		a.ID, a.OrganizerID, a.Label,
		a.PayeeName, a.PayeeINN, a.PayeeKPP, a.BankName, a.BankBIC, a.BankAccount, a.BankCorrAccount,
		a.CreatedAt, a.UpdatedAt,
	)
	return err
}

func (r *BankAccountRepo) Update(ctx context.Context, a *bankaccount.BankAccount) error {
	q := Querier(ctx, r.db)
	res, err := q.ExecContext(ctx, `
		UPDATE organizer_bank_accounts SET
			label=$2,
			payee_name=$3, payee_inn=$4, payee_kpp=$5,
			bank_name=$6, bank_bic=$7, bank_account=$8, bank_corr_account=$9,
			updated_at=$10
		WHERE id=$1`,
		a.ID, a.Label,
		a.PayeeName, a.PayeeINN, a.PayeeKPP, a.BankName, a.BankBIC, a.BankAccount, a.BankCorrAccount,
		a.UpdatedAt,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *BankAccountRepo) Delete(ctx context.Context, id uuid.UUID) error {
	q := Querier(ctx, r.db)
	res, err := q.ExecContext(ctx, `DELETE FROM organizer_bank_accounts WHERE id=$1`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *BankAccountRepo) FindByID(ctx context.Context, id uuid.UUID) (*bankaccount.BankAccount, error) {
	q := Querier(ctx, r.db)
	row := q.QueryRowContext(ctx, `SELECT `+bankAccountCols+` FROM organizer_bank_accounts WHERE id=$1`, id)
	a, err := scanBankAccount(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return a, err
}

func (r *BankAccountRepo) ListByOrganizer(ctx context.Context, organizerID uuid.UUID) ([]*bankaccount.BankAccount, error) {
	q := Querier(ctx, r.db)
	rows, err := q.QueryContext(ctx, `
		SELECT `+bankAccountCols+` FROM organizer_bank_accounts
		WHERE organizer_id=$1 ORDER BY updated_at DESC`, organizerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*bankaccount.BankAccount
	for rows.Next() {
		a, err := scanBankAccount(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func scanBankAccount(scan func(dest ...any) error) (*bankaccount.BankAccount, error) {
	var a bankaccount.BankAccount
	err := scan(
		&a.ID, &a.OrganizerID, &a.Label,
		&a.PayeeName, &a.PayeeINN, &a.PayeeKPP, &a.BankName, &a.BankBIC, &a.BankAccount, &a.BankCorrAccount,
		&a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &a, nil
}
