package postgres

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/document"
)

type CoinvestDocumentRepo struct {
	db *sql.DB
}

func NewCoinvestDocumentRepo(db *sql.DB) *CoinvestDocumentRepo {
	return &CoinvestDocumentRepo{db: db}
}

const coinvestDocCols = `
	id, coinvest_id, required_document_type_id, description, original_filename, content_type,
	size_bytes, storage_key, uploaded_by, created_at`

func (r *CoinvestDocumentRepo) Create(ctx context.Context, f *document.File) error {
	_, err := Querier(ctx, r.db).ExecContext(ctx, `
		INSERT INTO coinvest_documents (
			id, coinvest_id, required_document_type_id, description, original_filename, content_type,
			size_bytes, storage_key, uploaded_by, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		f.ID, f.CoinvestID, uuidPtr(f.RequiredDocumentTypeID), f.Description, f.OriginalFilename, f.ContentType,
		f.SizeBytes, f.StorageKey, f.UploadedBy, f.CreatedAt,
	)
	return err
}

func (r *CoinvestDocumentRepo) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := Querier(ctx, r.db).ExecContext(ctx, `DELETE FROM coinvest_documents WHERE id=$1`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *CoinvestDocumentRepo) DetachType(ctx context.Context, typeID uuid.UUID, fallbackDescription string) error {
	_, err := Querier(ctx, r.db).ExecContext(ctx, `
		UPDATE coinvest_documents SET
			required_document_type_id = NULL,
			description = CASE
				WHEN TRIM(description) = '' THEN $2
				ELSE description
			END
		WHERE required_document_type_id = $1`,
		typeID, fallbackDescription,
	)
	return err
}

func (r *CoinvestDocumentRepo) FindByID(ctx context.Context, id uuid.UUID) (*document.File, error) {
	row := Querier(ctx, r.db).QueryRowContext(ctx, `SELECT `+coinvestDocCols+` FROM coinvest_documents WHERE id=$1`, id)
	return scanCoinvestDoc(row.Scan)
}

func (r *CoinvestDocumentRepo) ListByCoinvest(ctx context.Context, coinvestID uuid.UUID) ([]*document.File, error) {
	rows, err := Querier(ctx, r.db).QueryContext(ctx, `
		SELECT `+coinvestDocCols+` FROM coinvest_documents
		WHERE coinvest_id=$1 ORDER BY created_at ASC`, coinvestID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*document.File
	for rows.Next() {
		f, err := scanCoinvestDoc(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func uuidPtr(id *uuid.UUID) any {
	if id == nil {
		return nil
	}
	return *id
}

func scanCoinvestDoc(scan func(dest ...any) error) (*document.File, error) {
	var f document.File
	var typeID sql.NullString
	var uploadedBy sql.NullString
	err := scan(
		&f.ID, &f.CoinvestID, &typeID, &f.Description, &f.OriginalFilename, &f.ContentType,
		&f.SizeBytes, &f.StorageKey, &uploadedBy, &f.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	if typeID.Valid {
		if id, err := uuid.Parse(typeID.String); err == nil {
			f.RequiredDocumentTypeID = &id
		}
	}
	if uploadedBy.Valid {
		if id, err := uuid.Parse(uploadedBy.String); err == nil {
			f.UploadedBy = &id
		}
	}
	return &f, nil
}
