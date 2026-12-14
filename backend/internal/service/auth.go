package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/models"
	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/repository"
)

// dummyHashCost совпадает со стоимостью хешей при сидировании, чтобы сравнение
// отсутствующего логина занимало столько же времени, сколько неверный пароль.
const dummyHashCost = 10

type authStore interface {
	FindEmployeeByLogin(ctx context.Context, login string) (models.Employee, error)
	CreateSession(ctx context.Context, session models.NewSession) error
	FindSession(ctx context.Context, id string) (models.StoredSession, error)
	DeleteSession(ctx context.Context, id string) error
}

// AuthService проверяет пароль, выпускает сессию и разбирает её по cookie.
type AuthService struct {
	store   authStore
	limiter *LoginLimiter
	clock   Clock
	ttl     time.Duration
	dummy   []byte
	log     *slog.Logger
}

func NewAuthService(store authStore, ttl time.Duration, clock Clock, log *slog.Logger) (*AuthService, error) {
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return nil, fmt.Errorf("подготовка проверки пароля: %w", err)
	}
	dummy, err := bcrypt.GenerateFromPassword(secret, dummyHashCost)
	if err != nil {
		return nil, fmt.Errorf("подготовка проверки пароля: %w", err)
	}
	return newAuthService(store, ttl, clock, log, dummy), nil
}

func newAuthService(store authStore, ttl time.Duration, clock Clock, log *slog.Logger, dummy []byte) *AuthService {
	if clock == nil {
		clock = SystemClock{}
	}
	return &AuthService{
		store:   store,
		limiter: NewLoginLimiter(),
		clock:   clock,
		ttl:     ttl,
		dummy:   dummy,
		log:     log,
	}
}

func (s *AuthService) Login(ctx context.Context, login, password, ip string) (models.AuthResult, error) {
	key := loginAttemptKey(login, ip)
	now := s.clock.Now()
	if s.limiter.Blocked(key, now) {
		s.log.Info("вход заблокирован", "login", login, "ip", ip)
		return models.AuthResult{}, models.TooManyAttempts()
	}

	emp, err := s.store.FindEmployeeByLogin(ctx, login)
	hash := s.dummy
	if err == nil {
		hash = []byte(emp.PasswordHash)
	} else if !errors.Is(err, repository.ErrNotFound) {
		return models.AuthResult{}, fmt.Errorf("поиск пользователя: %w", err)
	}

	passwordOK := bcrypt.CompareHashAndPassword(hash, []byte(password)) == nil
	if err != nil || !passwordOK {
		s.limiter.Fail(key, now)
		s.log.Info("неудачный вход", "login", login, "ip", ip)
		return models.AuthResult{}, models.InvalidCredentials()
	}

	sessionID, err := newToken()
	if err != nil {
		return models.AuthResult{}, err
	}
	csrf, err := newToken()
	if err != nil {
		return models.AuthResult{}, err
	}
	expires := now.Add(s.ttl)
	if err := s.store.CreateSession(ctx, models.NewSession{
		ID:         sessionID,
		EmployeeID: emp.ID,
		CSRFToken:  csrf,
		ExpiresAt:  expires,
	}); err != nil {
		return models.AuthResult{}, err
	}

	s.log.Info("пользователь вошёл", "employee_id", emp.ID)
	return models.AuthResult{
		SessionID: sessionID,
		CSRFToken: csrf,
		ExpiresAt: expires,
		User: models.AuthUser{
			ID:        emp.ID,
			FullName:  emp.FullName,
			Login:     emp.Login,
			Role:      emp.Role,
			CSRFToken: csrf,
		},
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, sessionID string) error {
	if err := s.store.DeleteSession(ctx, sessionID); err != nil {
		return err
	}
	return nil
}

// Resolve загружает действующую сессию. Просроченная удаляется и даёт 401.
func (s *AuthService) Resolve(ctx context.Context, sessionID string) (models.Principal, error) {
	stored, err := s.store.FindSession(ctx, sessionID)
	if errors.Is(err, repository.ErrNotFound) {
		return models.Principal{}, models.Unauthorized()
	}
	if err != nil {
		return models.Principal{}, err
	}
	if !stored.ExpiresAt.After(s.clock.Now()) {
		if delErr := s.store.DeleteSession(ctx, sessionID); delErr != nil {
			s.log.Error("не удалось удалить просроченную сессию", "error", delErr)
		}
		return models.Principal{}, models.Unauthorized()
	}
	return stored.Principal, nil
}

func newToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("генерация токена: %w", err)
	}
	return hex.EncodeToString(buf), nil
}
