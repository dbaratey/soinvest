package postgres

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain/audit"
)

type AuditRepo struct {
	db *sql.DB
}

func NewAuditRepo(db *sql.DB) *AuditRepo {
	return &AuditRepo{db: db}
}

func (r *AuditRepo) Append(ctx context.Context, e *audit.Entry) error {
	meta, err := json.Marshal(e.Meta)
	if err != nil {
		meta = []byte("{}")
	}
	if meta == nil {
		meta = []byte("{}")
	}
	q := Querier(ctx, r.db)
	_, err = q.ExecContext(ctx, `
		INSERT INTO audit_logs (
			id, occurred_at, actor_id, actor_role, action, entity_type, entity_id, success, meta
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		e.ID, e.OccurredAt, e.ActorID, e.ActorRole, e.Action, e.EntityType, e.EntityID, e.Success, meta,
	)
	return err
}

func (r *AuditRepo) List(ctx context.Context, f audit.ListFilter) ([]*audit.Entry, error) {
	limit := f.Limit
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	offset := f.Offset
	if offset < 0 {
		offset = 0
	}

	q := `
		SELECT id, occurred_at, actor_id, actor_role, action, entity_type, entity_id, success, meta
		FROM audit_logs
		WHERE ($1 = '' OR action = $1)
		  AND ($2 = '' OR entity_type = $2)
		ORDER BY occurred_at DESC
		LIMIT $3 OFFSET $4`
	rows, err := Querier(ctx, r.db).QueryContext(ctx, q, f.Action, f.EntityType, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*audit.Entry
	for rows.Next() {
		var e audit.Entry
		var actorID, entityID sql.NullString
		var metaRaw []byte
		if err := rows.Scan(
			&e.ID, &e.OccurredAt, &actorID, &e.ActorRole, &e.Action, &e.EntityType, &entityID, &e.Success, &metaRaw,
		); err != nil {
			return nil, err
		}
		if actorID.Valid {
			if id, err := uuid.Parse(actorID.String); err == nil {
				e.ActorID = &id
			}
		}
		if entityID.Valid {
			if id, err := uuid.Parse(entityID.String); err == nil {
				e.EntityID = &id
			}
		}
		e.Meta = map[string]any{}
		if len(metaRaw) > 0 {
			_ = json.Unmarshal(metaRaw, &e.Meta)
		}
		out = append(out, &e)
	}
	return out, rows.Err()
}
