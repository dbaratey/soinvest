package list_audit_logs

import (
	"context"

	"github.com/soinvest/soinvest/backend/internal/domain/audit"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
)

type UseCase struct {
	audit out.AuditRepository
}

func New(audit out.AuditRepository) *UseCase {
	return &UseCase{audit: audit}
}

func (uc *UseCase) Execute(ctx context.Context, f audit.ListFilter) ([]*audit.Entry, error) {
	return uc.audit.List(ctx, f)
}
