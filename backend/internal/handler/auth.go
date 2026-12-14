package handler

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/models"
)

type sessionService interface {
	Login(ctx context.Context, login, password, ip string) (models.AuthResult, error)
	Logout(ctx context.Context, sessionID string) error
}

// AuthHandler обслуживает вход, выход и текущего пользователя.
type AuthHandler struct {
	svc          sessionService
	cookieSecure bool
	log          *slog.Logger
}

func NewAuthHandler(svc sessionService, cookieSecure bool, log *slog.Logger) *AuthHandler {
	return &AuthHandler{svc: svc, cookieSecure: cookieSecure, log: log}
}

type loginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var body loginRequest
	if err := decodeJSON(r, &body); err != nil {
		WriteError(h.log, w, err)
		return
	}
	body.Login = strings.TrimSpace(body.Login)
	fields := map[string]string{}
	if body.Login == "" {
		fields["login"] = "Укажите логин"
	}
	if body.Password == "" {
		fields["password"] = "Укажите пароль"
	}
	if len(fields) > 0 {
		WriteError(h.log, w, models.Validation(fields))
		return
	}

	result, err := h.svc.Login(r.Context(), body.Login, body.Password, clientIP(r))
	if err != nil {
		WriteError(h.log, w, err)
		return
	}
	setSessionCookie(w, result.SessionID, result.ExpiresAt, h.cookieSecure)
	WriteJSON(w, http.StatusOK, result.User)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	principal, ok := models.PrincipalFrom(r.Context())
	if !ok {
		WriteError(h.log, w, models.Unauthorized())
		return
	}
	if err := h.svc.Logout(r.Context(), principal.SessionID); err != nil {
		WriteError(h.log, w, err)
		return
	}
	clearSessionCookie(w, h.cookieSecure)
	WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	principal, ok := models.PrincipalFrom(r.Context())
	if !ok {
		WriteError(h.log, w, models.Unauthorized())
		return
	}
	WriteJSON(w, http.StatusOK, principal.AuthUser())
}

func setSessionCookie(w http.ResponseWriter, sessionID string, expires time.Time, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     models.SessionCookieName,
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   secure,
		Expires:  expires,
		MaxAge:   int(time.Until(expires).Seconds()),
	})
}

func clearSessionCookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     models.SessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   secure,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
	})
}

func clientIP(r *http.Request) string {
	if ip := strings.TrimSpace(r.Header.Get("X-Real-IP")); ip != "" {
		if i := strings.IndexByte(ip, ','); i >= 0 {
			ip = strings.TrimSpace(ip[:i])
		}
		return ip
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
