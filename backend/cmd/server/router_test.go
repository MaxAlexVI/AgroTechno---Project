package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/handler"
	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/models"
)

func TestRouterAuthAndErrors(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	authH := handler.NewAuthHandler(okAuth{}, true, log)
	h := newRouter(log, okResolver{}, handler.NewHealthHandler(okHealth{}, log), authH, handler.NewReferenceHandler(okRefs{}, log), handler.NewTaskHandler(okTasks{}, log))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status":"ok"`) {
		t.Fatal(rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/missing", nil))
	assertCode(t, rec, http.StatusNotFound, models.CodeNotFound)

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/health", nil))
	assertCode(t, rec, http.StatusMethodNotAllowed, models.CodeNotFound)

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/auth/me", nil))
	assertCode(t, rec, http.StatusUnauthorized, models.CodeUnauthorized)

	login := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(`{"login":"manager","password":"secret"}`))
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, login)
	if rec.Code != http.StatusOK {
		t.Fatal(rec.Body.String())
	}

	me := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	me.AddCookie(&http.Cookie{Name: models.SessionCookieName, Value: "session"})
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, me)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"csrf_token":"csrf-token"`) {
		t.Fatal(rec.Code, rec.Body.String())
	}

	logout := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
	logout.AddCookie(&http.Cookie{Name: models.SessionCookieName, Value: "session"})
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, logout)
	assertCode(t, rec, http.StatusForbidden, models.CodeCSRFInvalid)

	logout = httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
	logout.AddCookie(&http.Cookie{Name: models.SessionCookieName, Value: "session"})
	logout.Header.Set(models.CSRFHeader, "csrf-token")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, logout)
	if rec.Code != http.StatusOK {
		t.Fatal(rec.Code, rec.Body.String())
	}

	worker := httptest.NewRequest(http.MethodGet, "/api/references", nil)
	worker.AddCookie(&http.Cookie{Name: models.SessionCookieName, Value: "worker-session"})
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, worker)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "workers") {
		t.Fatal(rec.Code, rec.Body.String())
	}

	manager := httptest.NewRequest(http.MethodGet, "/api/references", nil)
	manager.AddCookie(&http.Cookie{Name: models.SessionCookieName, Value: "session"})
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, manager)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"workers"`) {
		t.Fatal(rec.Code, rec.Body.String())
	}
}

func TestHealthFailure(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := newRouter(
		log,
		okResolver{},
		handler.NewHealthHandler(failHealth{}, log),
		handler.NewAuthHandler(okAuth{}, false, log),
		handler.NewReferenceHandler(okRefs{}, log),
		handler.NewTaskHandler(okTasks{}, log),
	)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	assertCode(t, rec, http.StatusInternalServerError, models.CodeInternalError)
	if strings.Contains(rec.Body.String(), "database down") {
		t.Fatal("technical details leaked")
	}
}

func assertCode(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Code != code {
		t.Fatalf("code %s", body.Code)
	}
}

type okHealth struct{}

func (okHealth) Check(context.Context) error { return nil }

type failHealth struct{}

func (failHealth) Check(context.Context) error { return errHealth }

type errHealthT struct{}

func (errHealthT) Error() string { return "database down" }

var errHealth = errHealthT{}

type okAuth struct{}

func (okAuth) Login(context.Context, string, string, string) (models.AuthResult, error) {
	return models.AuthResult{
		SessionID: "session",
		CSRFToken: "csrf-token",
		ExpiresAt: time.Now().Add(time.Hour),
		User:      models.AuthUser{ID: 1, FullName: "Иванов Иван Иванович", Login: "manager", Role: models.RoleManager, CSRFToken: "csrf-token"},
	}, nil
}

func (okAuth) Logout(context.Context, string) error { return nil }

type okResolver struct{}

func (okResolver) Resolve(_ context.Context, id string) (models.Principal, error) {
	switch id {
	case "session":
		return models.Principal{ID: 1, FullName: "Иванов Иван Иванович", Login: "manager", Role: models.RoleManager, SessionID: id, CSRFToken: "csrf-token"}, nil
	case "worker-session":
		return models.Principal{ID: 2, FullName: "Петров Пётр Петрович", Login: "worker1", Role: models.RoleWorker, SessionID: id, CSRFToken: "csrf-token"}, nil
	default:
		return models.Principal{}, models.Unauthorized()
	}
}

type okRefs struct{}

type okTasks struct{}

func (okTasks) List(context.Context, models.Principal, models.TaskListParams) (models.TaskList, error) {
	return models.TaskList{Items: []models.TaskListItem{{
		ID: 1, Title: "Вспашка", Status: models.TaskNotStarted, Kind: models.KindIndividual,
		Progress: models.Progress{Total: 1},
	}}}, nil
}

func (okTasks) Get(context.Context, models.Principal, int) (models.TaskDetail, error) {
	return models.TaskDetail{}, nil
}

func (okTasks) Create(context.Context, models.Principal, models.TaskInput) (models.TaskDetail, error) {
	return models.TaskDetail{ID: 1}, nil
}

func (okTasks) Update(context.Context, models.Principal, int, models.TaskInput) (models.TaskDetail, error) {
	return models.TaskDetail{}, nil
}

func (okTasks) Approve(context.Context, models.Principal, int) (models.TaskDetail, error) {
	return models.TaskDetail{}, nil
}

func (okTasks) Cancel(context.Context, models.Principal, int, *string) (models.TaskDetail, error) {
	return models.TaskDetail{}, nil
}

func (okTasks) Start(context.Context, models.Principal, int) (models.TaskDetail, error) {
	return models.TaskDetail{}, nil
}

func (okTasks) Complete(context.Context, models.Principal, int, *string) (models.TaskDetail, error) {
	return models.TaskDetail{}, nil
}

func (okTasks) Summary(context.Context, models.Principal, string, string) (models.Summary, error) {
	return models.Summary{}, nil
}

func TestRouterTaskAccess(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := newRouter(
		log,
		okResolver{},
		handler.NewHealthHandler(okHealth{}, log),
		handler.NewAuthHandler(okAuth{}, false, log),
		handler.NewReferenceHandler(okRefs{}, log),
		handler.NewTaskHandler(okTasks{}, log),
	)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/tasks", nil))
	assertCode(t, rec, http.StatusUnauthorized, models.CodeUnauthorized)

	workerList := httptest.NewRequest(http.MethodGet, "/api/tasks", nil)
	workerList.AddCookie(&http.Cookie{Name: models.SessionCookieName, Value: "worker-session"})
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, workerList)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"items"`) {
		t.Fatal(rec.Code, rec.Body.String())
	}

	workerCreate := httptest.NewRequest(http.MethodPost, "/api/tasks", bytes.NewBufferString(`{}`))
	workerCreate.AddCookie(&http.Cookie{Name: models.SessionCookieName, Value: "worker-session"})
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, workerCreate)
	assertCode(t, rec, http.StatusForbidden, models.CodeCSRFInvalid)

	workerCreate = httptest.NewRequest(http.MethodPost, "/api/tasks", bytes.NewBufferString(`{}`))
	workerCreate.AddCookie(&http.Cookie{Name: models.SessionCookieName, Value: "worker-session"})
	workerCreate.Header.Set(models.CSRFHeader, "csrf-token")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, workerCreate)
	assertCode(t, rec, http.StatusForbidden, models.CodeForbidden)

	workerSummary := httptest.NewRequest(http.MethodGet, "/api/summary", nil)
	workerSummary.AddCookie(&http.Cookie{Name: models.SessionCookieName, Value: "worker-session"})
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, workerSummary)
	assertCode(t, rec, http.StatusForbidden, models.CodeForbidden)

	managerSummary := httptest.NewRequest(http.MethodGet, "/api/summary", nil)
	managerSummary.AddCookie(&http.Cookie{Name: models.SessionCookieName, Value: "session"})
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, managerSummary)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"by_status"`) {
		t.Fatal(rec.Code, rec.Body.String())
	}
}

func (okRefs) List(_ context.Context, role string) (models.ReferenceList, error) {
	list := models.ReferenceList{
		Plots:     []models.NamedRef{{ID: 1, Name: "Поле №1"}},
		WorkTypes: []models.NamedRef{{ID: 1, Name: "Вспашка"}},
	}
	if role == models.RoleManager {
		list.ForManager = true
		list.Workers = []models.WorkerRef{{ID: 2, FullName: "Петров Пётр Петрович"}}
	}
	return list, nil
}
