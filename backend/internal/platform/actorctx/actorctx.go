package actorctx

import (
	"context"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain/user"
)

type key int

const (
	userIDKey key = iota + 1
	roleKey
)

func With(ctx context.Context, userID uuid.UUID, role user.Role) context.Context {
	ctx = context.WithValue(ctx, userIDKey, userID)
	ctx = context.WithValue(ctx, roleKey, role)
	return ctx
}

func UserID(ctx context.Context) (uuid.UUID, bool) {
	v, ok := ctx.Value(userIDKey).(uuid.UUID)
	return v, ok && v != uuid.Nil
}

func Role(ctx context.Context) user.Role {
	v, _ := ctx.Value(roleKey).(user.Role)
	return v
}
