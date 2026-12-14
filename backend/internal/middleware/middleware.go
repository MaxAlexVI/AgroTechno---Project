package middleware

import (
	"context"
	"crypto/subtle"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/handler"
	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/models"
)

// SessionResolver восстанавливает пользователя по идентификатору сессии.
type SessionResolver interface {
	Resolve(ctx context.Context, sessionID string) (models.Principal, error)
}

// Authenticate требует действующую cookie session_id. Нет сессии или срок истёк — 401.
func Authenticate(log *slog.Logger, resolver SessionResolver) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(models.SessionCookieName)
			if err != nil || cookie.Value == "" {
				handler.WriteError(log, w, models.Unauthorized())
				return
			}
			principal, err := resolver.Resolve(r.Context(), cookie.Value)
			if err != nil {
				handler.WriteError(log, w, err)
				return
			}
			next.ServeHTTP(w, r.WithContext(models.WithPrincipal(r.Context(), principal)))
		})
	}
}

// CSRF требует заголовок X-CSRF-Token на изменяющих запросах. Сравнение без утечки по времени.
func CSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		default:
			next.ServeHTTP(w, r)
			return
		}
		principal, ok := models.PrincipalFrom(r.Context())
		if !ok {
			handler.WriteError(nil, w, models.Unauthorized())
			return
		}
		if !tokensEqual(principal.CSRFToken, r.Header.Get(models.CSRFHeader)) {
			handler.WriteError(nil, w, models.CSRFInvalid())
			return
		}
		next.ServeHTTP(w, r)
	})
}

func tokensEqual(expected, provided string) bool {
	if len(expected) != len(provided) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(expected), []byte(provided)) == 1
}

// RequireRole пускает только перечисленные роли. Проверка роли идёт до поиска сущности.
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]struct{}, len(roles))
	for _, role := range roles {
		allowed[role] = struct{}{}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			principal, ok := models.PrincipalFrom(r.Context())
			if !ok {
				handler.WriteError(nil, w, models.Unauthorized())
				return
			}
			if _, ok := allowed[principal.Role]; !ok {
				handler.WriteError(nil, w, models.Forbidden())
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// Recover перехватывает панику и отвечает 500 без стека в теле.
func Recover(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				rec := recover()
				if rec == nil {
					return
				}
				log.Error("паника", "panic", rec, "stack", string(debug.Stack()))
				handler.WriteError(log, w, models.Internal())
			}()
			next.ServeHTTP(w, r)
		})
	}
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(b)
}

func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// RequestLogger пишет метод, путь, статус и длительность. Тело запроса не логируется.
func RequestLogger(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			sw := &statusWriter{ResponseWriter: w}
			next.ServeHTTP(sw, r)
			if r.URL.Path == "/api/health" && sw.status == http.StatusOK {
				return
			}
			log.Info("http",
				"method", r.Method,
				"path", r.URL.Path,
				"status", sw.status,
				"duration_ms", time.Since(start).Milliseconds(),
				"remote", r.RemoteAddr,
			)
		})
	}
}
