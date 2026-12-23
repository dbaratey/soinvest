package auditrec

import (
	"context"
	"log/slog"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain/audit"
	"github.com/soinvest/soinvest/backend/internal/platform/actorctx"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
)

type Recorder struct {
	repo  out.AuditRepository
	clock out.Clock
	log   *slog.Logger
}

func New(repo out.AuditRepository, clock out.Clock, log *slog.Logger) *Recorder {
	if log == nil {
		log = slog.Default()
	}
	return &Recorder{repo: repo, clock: clock, log: log}
}

func (r *Recorder) Write(ctx context.Context, action, entityType string, entityID *uuid.UUID, success bool, meta map[string]any) {
	if r == nil || r.repo == nil {
		return
	}
	if meta == nil {
		meta = map[string]any{}
	}
	e := &audit.Entry{
		ID:         uuid.New(),
		OccurredAt: r.clock.Now().UTC(),
		ActorRole:  string(actorctx.Role(ctx)),
		Action:     action,
		EntityType: entityType,
		EntityID:   entityID,
		Success:    success,
		Meta:       meta,
	}
	if id, ok := actorctx.UserID(ctx); ok {
		e.ActorID = &id
	}
	if err := r.repo.Append(ctx, e); err != nil {
		r.log.Error("audit append failed", "action", action, "err", err)
	}
}

func ID(id uuid.UUID) *uuid.UUID { return &id }

func (r *Recorder) Status(ctx context.Context, action, entityType string, entityID uuid.UUID, from, to string, meta map[string]any) {
	if meta == nil {
		meta = map[string]any{}
	}
	meta["from"] = from
	meta["to"] = to
	r.Write(ctx, action, entityType, ID(entityID), true, meta)
}
