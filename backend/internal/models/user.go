package models

import (
	"context"
	"time"
)

const (
	RoleManager = "manager"
	RoleWorker  = "worker"

	SessionCookieName = "session_id"
	CSRFHeader        = "X-CSRF-Token"
)

// Employee — учётная запись с хешем пароля. Хеш наружу не сериализуется.
type Employee struct {
	ID           int
	FullName     string
	Login        string
	PasswordHash string
	Role         string
}

// Principal — аутентифицированный пользователь текущего запроса.
type Principal struct {
	ID        int
	FullName  string
	Login     string
	Role      string
	SessionID string
	CSRFToken string
}

type principalKey struct{}

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

func PrincipalFrom(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(Principal)
	return p, ok
}

// AuthUser — публичные данные пользователя и CSRF-токен (ответ login и /auth/me).
type AuthUser struct {
	ID        int    `json:"id"`
	FullName  string `json:"full_name"`
	Login     string `json:"login"`
	Role      string `json:"role"`
	CSRFToken string `json:"csrf_token"`
}

func (p Principal) AuthUser() AuthUser {
	return AuthUser{
		ID:        p.ID,
		FullName:  p.FullName,
		Login:     p.Login,
		Role:      p.Role,
		CSRFToken: p.CSRFToken,
	}
}

// AuthResult — новая сессия после успешного входа.
type AuthResult struct {
	SessionID string
	CSRFToken string
	ExpiresAt time.Time
	User      AuthUser
}

// StoredSession — сессия из БД вместе со сроком действия.
type StoredSession struct {
	Principal Principal
	ExpiresAt time.Time
}

// NewSession — данные для INSERT в sessions.
type NewSession struct {
	ID         string
	EmployeeID int
	CSRFToken  string
	ExpiresAt  time.Time
}
