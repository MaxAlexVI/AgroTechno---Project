package service

import (
	"context"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/models"
	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/repository"
)

var (
	testDummy []byte
	testHash  []byte
)

func TestMain(m *testing.M) {
	var err error
	testDummy, err = bcrypt.GenerateFromPassword([]byte("dummy"), dummyHashCost)
	if err != nil {
		panic(err)
	}
	testHash, err = bcrypt.GenerateFromPassword([]byte("secret"), dummyHashCost)
	if err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

func TestLoginFiveFailuresThenBlockDoesNotExtend(t *testing.T) {
	start := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	clock := &stubClock{now: start}
	store := &memStore{user: manager()}
	svc := newAuthService(store, 12*time.Hour, clock, discardLog(), testDummy)

	for i := 0; i < loginAttemptLimit; i++ {
		_, err := svc.Login(context.Background(), "manager", "wrong", "203.0.113.5")
		assertCode(t, err, models.CodeInvalidCredentials)
	}
	if len(store.sessions) != 0 {
		t.Fatal("session created on failed login")
	}

	_, err := svc.Login(context.Background(), "manager", "secret", "203.0.113.5")
	assertCode(t, err, models.CodeTooManyAttempts)
	if len(store.sessions) != 0 {
		t.Fatal("blocked login created a session")
	}

	_, err = svc.Login(context.Background(), "manager", "secret", "203.0.113.6")
	if err != nil {
		t.Fatal(err)
	}

	clock.now = start.Add(loginAttemptWindow - time.Nanosecond)
	_, err = svc.Login(context.Background(), "manager", "secret", "203.0.113.5")
	assertCode(t, err, models.CodeTooManyAttempts)

	clock.now = start.Add(loginAttemptWindow)
	result, err := svc.Login(context.Background(), "manager", "secret", "203.0.113.5")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := hex.DecodeString(result.SessionID)
	if err != nil || len(raw) != 32 {
		t.Fatalf("session id %q", result.SessionID)
	}
	csrf, err := hex.DecodeString(result.CSRFToken)
	if err != nil || len(csrf) != 32 || result.CSRFToken == result.SessionID {
		t.Fatalf("csrf %q", result.CSRFToken)
	}
	if result.User.Role != models.RoleManager || result.User.CSRFToken != result.CSRFToken {
		t.Fatalf("%+v", result.User)
	}
}

func TestLoginUnknownUserSameCode(t *testing.T) {
	svc := newAuthService(&memStore{}, time.Hour, stubClock{now: time.Now()}, discardLog(), testDummy)
	_, err := svc.Login(context.Background(), "nobody", "secret", "127.0.0.1")
	assertCode(t, err, models.CodeInvalidCredentials)
}

func TestResolveExpiredSession(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	store := &memStore{sessions: map[string]models.StoredSession{
		"expired": {
			ExpiresAt: now,
			Principal: models.Principal{ID: 1, SessionID: "expired", CSRFToken: "csrf", Role: models.RoleWorker},
		},
		"alive": {
			ExpiresAt: now.Add(time.Minute),
			Principal: models.Principal{ID: 2, FullName: "Петров Пётр Петрович", Login: "worker1", Role: models.RoleWorker, SessionID: "alive", CSRFToken: "token"},
		},
	}}
	svc := newAuthService(store, time.Hour, stubClock{now: now}, discardLog(), testDummy)

	_, err := svc.Resolve(context.Background(), "missing")
	assertCode(t, err, models.CodeUnauthorized)

	_, err = svc.Resolve(context.Background(), "expired")
	assertCode(t, err, models.CodeUnauthorized)
	if _, ok := store.sessions["expired"]; ok {
		t.Fatal("expired session was not deleted")
	}

	p, err := svc.Resolve(context.Background(), "alive")
	if err != nil || p.Login != "worker1" {
		t.Fatalf("%+v %v", p, err)
	}
}

type stubClock struct{ now time.Time }

func (c stubClock) Now() time.Time { return c.now }

type memStore struct {
	user     models.Employee
	sessions map[string]models.StoredSession
}

func manager() models.Employee {
	return models.Employee{
		ID: 1, FullName: "Иванов Иван Иванович", Login: "manager",
		PasswordHash: string(testHash), Role: models.RoleManager,
	}
}

func (m *memStore) FindEmployeeByLogin(_ context.Context, login string) (models.Employee, error) {
	if m.user.Login == login {
		return m.user, nil
	}
	return models.Employee{}, repository.ErrNotFound
}

func (m *memStore) CreateSession(_ context.Context, session models.NewSession) error {
	if m.sessions == nil {
		m.sessions = map[string]models.StoredSession{}
	}
	m.sessions[session.ID] = models.StoredSession{
		ExpiresAt: session.ExpiresAt,
		Principal: models.Principal{
			ID: m.user.ID, FullName: m.user.FullName, Login: m.user.Login, Role: m.user.Role,
			SessionID: session.ID, CSRFToken: session.CSRFToken,
		},
	}
	return nil
}

func (m *memStore) FindSession(_ context.Context, id string) (models.StoredSession, error) {
	stored, ok := m.sessions[id]
	if !ok {
		return models.StoredSession{}, repository.ErrNotFound
	}
	return stored, nil
}

func (m *memStore) DeleteSession(_ context.Context, id string) error {
	delete(m.sessions, id)
	return nil
}

func assertCode(t *testing.T, err error, code string) {
	t.Helper()
	var app *models.AppError
	if !errors.As(err, &app) || app.Code != code {
		t.Fatalf("got %v want %s", err, code)
	}
}

func discardLog() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}
