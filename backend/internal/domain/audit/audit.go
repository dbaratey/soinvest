package audit

import (
	"time"

	"github.com/google/uuid"
)

const (
	EntityUser         = "user"
	EntityCoinvest     = "coinvest"
	EntityContribution = "contribution"
	EntityPayout       = "payout"

	ActionLoginSuccess   = "user.login.success"
	ActionLoginFailure   = "user.login.failure"
	ActionLoginDenied    = "user.login.denied"
	ActionRegister       = "user.register"
	ActionUserApprove    = "user.approve"
	ActionUserReject     = "user.reject"
	ActionUserCreate     = "user.create"
	ActionUserUpdate     = "user.update"
	ActionUserDelete     = "user.delete"

	ActionCoinvestStatus = "coinvest.status"
	ActionCoinvestDelete = "coinvest.delete"

	ActionContributionStatus = "contribution.status"
	ActionPayoutStatus       = "payout.status"
)

type Entry struct {
	ID         uuid.UUID
	OccurredAt time.Time
	ActorID    *uuid.UUID
	ActorRole  string
	Action     string
	EntityType string
	EntityID   *uuid.UUID
	Success    bool
	Meta       map[string]any
}

type ListFilter struct {
	Action     string
	EntityType string
	Limit      int
	Offset     int
}
