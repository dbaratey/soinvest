package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/user"
	"github.com/soinvest/soinvest/backend/internal/platform/actorctx"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
)

func UserIDFromCtx(ctx context.Context) uuid.UUID {
	id, _ := actorctx.UserID(ctx)
	return id
}

func RoleFromCtx(ctx context.Context) user.Role {
	return actorctx.Role(ctx)
}

func AuthMiddleware(tokens out.TokenService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			if len(h) < 8 || h[:7] != "Bearer " {
				writeError(w, domain.ErrUnauthorized)
				return
			}
			uid, role, _, err := tokens.Parse(h[7:])
			if err != nil {
				writeError(w, domain.ErrUnauthorized)
				return
			}
			ctx := actorctx.With(r.Context(), uid, role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireRole(roles ...user.Role) func(http.Handler) http.Handler {
	set := map[user.Role]struct{}{}
	for _, r := range roles {
		set[r] = struct{}{}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role := RoleFromCtx(r.Context())
			if _, ok := set[role]; !ok {
				writeError(w, domain.ErrForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	msg := "Внутренняя ошибка сервера"
	switch {
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
		msg = friendlyMsg(err, "Не найдено")
	case errors.Is(err, domain.ErrInvalidInput):
		status = http.StatusBadRequest
		msg = friendlyMsg(err, "Проверьте введённые данные")
	case errors.Is(err, domain.ErrUnauthorized):
		status = http.StatusUnauthorized
		msg = "Требуется авторизация"
	case errors.Is(err, domain.ErrInvalidCredentials):
		status = http.StatusUnauthorized
		msg = "Неверный email или пароль"
	case errors.Is(err, domain.ErrPendingApproval):
		status = http.StatusForbidden
		msg = "Аккаунт ожидает одобрения клуба. Войти можно после проверки."
	case errors.Is(err, domain.ErrRejectedAccount):
		status = http.StatusForbidden
		msg = "Заявка отклонена клубом. Обратитесь в поддержку клуба."
	case errors.Is(err, domain.ErrForbidden):
		status = http.StatusForbidden
		msg = "Недостаточно прав для этого действия"
	case errors.Is(err, domain.ErrEmailTaken):
		status = http.StatusConflict
		msg = "Этот email уже зарегистрирован"
	case errors.Is(err, domain.ErrConflict):
		status = http.StatusConflict
		msg = friendlyMsg(err, "Конфликт данных")
	case errors.Is(err, domain.ErrInvalidTransition):
		status = http.StatusConflict
		msg = "Это действие недоступно на текущем этапе соинвестирования"
	case errors.Is(err, domain.ErrOverFunding):
		status = http.StatusConflict
		msg = "Сумма заявки больше остатка до цели сбора (с учётом уже поданных заявок)"
	case errors.Is(err, domain.ErrInsufficientFunding):
		status = http.StatusConflict
		msg = "Цель сбора ещё не достигнута"
	}
	writeJSON(w, status, map[string]string{"error": msg})
}

func friendlyMsg(err error, fallback string) string {
	if err == nil {
		return fallback
	}
	msg := err.Error()
	// sentinel-only errors stay as fallback
	switch msg {
	case domain.ErrInvalidInput.Error(),
		domain.ErrNotFound.Error(),
		domain.ErrConflict.Error(),
		domain.ErrForbidden.Error(),
		domain.ErrUnauthorized.Error():
		return fallback
	default:
		return msg
	}
}

func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return domain.Invalid("Некорректный формат запроса. Проверьте заполнение полей")
	}
	return nil
}

type LoggerMiddleware struct {
	Log *slog.Logger
}

func (m LoggerMiddleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.Log.Info("request", "method", r.Method, "path", r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
