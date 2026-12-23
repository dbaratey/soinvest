package postgres

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
	"github.com/soinvest/soinvest/backend/internal/domain/document"
)

type RequiredDocTypeRepo struct {
	db *sql.DB
}

func NewRequiredDocTypeRepo(db *sql.DB) *RequiredDocTypeRepo {
	return &RequiredDocTypeRepo{db: db}
}

const requiredDocCols = `id, lot_type, code, title, sort_order, active, created_at, updated_at`

func (r *RequiredDocTypeRepo) Create(ctx context.Context, t *document.RequiredType) error {
	_, err := Querier(ctx, r.db).ExecContext(ctx, `
		INSERT INTO required_document_types (
			id, lot_type, code, title, sort_order, active, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		t.ID, t.LotType, t.Code, t.Title, t.SortOrder, t.Active, t.CreatedAt, t.UpdatedAt,
	)
	return err
}

func (r *RequiredDocTypeRepo) Update(ctx context.Context, t *document.RequiredType) error {
	res, err := Querier(ctx, r.db).ExecContext(ctx, `
		UPDATE required_document_types SET
			title=$2, sort_order=$3, active=$4, updated_at=$5
		WHERE id=$1`,
		t.ID, t.Title, t.SortOrder, t.Active, t.UpdatedAt,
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

func (r *RequiredDocTypeRepo) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := Querier(ctx, r.db).ExecContext(ctx, `DELETE FROM required_document_types WHERE id=$1`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *RequiredDocTypeRepo) FindByID(ctx context.Context, id uuid.UUID) (*document.RequiredType, error) {
	row := Querier(ctx, r.db).QueryRowContext(ctx, `SELECT `+requiredDocCols+` FROM required_document_types WHERE id=$1`, id)
	return scanRequiredDoc(row.Scan)
}

func (r *RequiredDocTypeRepo) ListByLotType(ctx context.Context, lotType coinvest.LotType, activeOnly bool) ([]*document.RequiredType, error) {
	q := `SELECT ` + requiredDocCols + ` FROM required_document_types WHERE lot_type=$1`
	if activeOnly {
		q += ` AND active=TRUE`
	}
	q += ` ORDER BY sort_order ASC, title ASC`
	rows, err := Querier(ctx, r.db).QueryContext(ctx, q, lotType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*document.RequiredType
	for rows.Next() {
		t, err := scanRequiredDoc(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *RequiredDocTypeRepo) ListAll(ctx context.Context) ([]*document.RequiredType, error) {
	rows, err := Querier(ctx, r.db).QueryContext(ctx, `
		SELECT `+requiredDocCols+` FROM required_document_types
		ORDER BY lot_type ASC, sort_order ASC, title ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*document.RequiredType
	for rows.Next() {
		t, err := scanRequiredDoc(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func scanRequiredDoc(scan func(dest ...any) error) (*document.RequiredType, error) {
	var t document.RequiredType
	var lotType string
	err := scan(&t.ID, &lotType, &t.Code, &t.Title, &t.SortOrder, &t.Active, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	t.LotType = coinvest.LotType(lotType)
	return &t, nil
}
