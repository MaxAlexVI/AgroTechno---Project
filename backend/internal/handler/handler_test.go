package handler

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

	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/models"
)

func TestWriteErrorOmitsFields(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteError(discardLog(), rec, models.Unauthorized())
	if rec.Code != http.StatusUnauthorized {
		t.Fatal(rec.Code)
	}
	if strings.Contains(rec.Body.String(), "fields") {
		t.Fatal(rec.Body.String())
	}
	var body errorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Code != models.CodeUnauthorized || body.Error != "Требуется авторизация" {
		t.Fatalf("%+v", body)
	}
}

func TestLoginValidationAndCookie(t *testing.T) {
	svc := &fakeAuth{}
	h := NewAuthHandler(svc, true, discardLog())

	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(`{"login":" manager ","password":"","extra":1}`))
	rec := httptest.NewRecorder()
	h.Login(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown field: %d %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(`{"login":" ","password":""}`))
	rec = httptest.NewRecorder()
	h.Login(rec, req)
	var body errorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Code != models.CodeValidationError || body.Fields["login"] == "" || body.Fields["password"] == "" {
		t.Fatalf("%+v", body)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(`{"login":"manager","password":"secret"}`))
	req.Header.Set("X-Real-IP", "203.0.113.9, 10.0.0.1")
	rec = httptest.NewRecorder()
	h.Login(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatal(rec.Body.String())
	}
	if svc.ip != "203.0.113.9" {
		t.Fatalf("ip %q", svc.ip)
	}
	res := rec.Result()
	defer res.Body.Close()
	var cookies []*http.Cookie
	for _, c := range res.Cookies() {
		if c.Name == models.SessionCookieName {
			cookies = append(cookies, c)
		}
	}
	if len(cookies) != 1 || cookies[0].Value != "session" || !cookies[0].HttpOnly || !cookies[0].Secure || cookies[0].SameSite != http.SameSiteLaxMode || cookies[0].Path != "/" {
		t.Fatalf("cookie %+v", cookies)
	}
	var user models.AuthUser
	if err := json.Unmarshal(rec.Body.Bytes(), &user); err != nil {
		t.Fatal(err)
	}
	if user.CSRFToken != "csrf-token" || user.Login != "manager" {
		t.Fatalf("%+v", user)
	}
}

func TestReferencesShape(t *testing.T) {
	h := NewReferenceHandler(fakeRefs{}, discardLog())

	req := httptest.NewRequest(http.MethodGet, "/api/references", nil)
	req = req.WithContext(models.WithPrincipal(req.Context(), models.Principal{Role: models.RoleWorker}))
	rec := httptest.NewRecorder()
	h.List(rec, req)
	if strings.Contains(rec.Body.String(), "workers") {
		t.Fatal(rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/references", nil)
	req = req.WithContext(models.WithPrincipal(req.Context(), models.Principal{Role: models.RoleManager}))
	rec = httptest.NewRecorder()
	h.List(rec, req)
	var resp struct {
		Plots     []models.NamedRef  `json:"plots"`
		WorkTypes []models.NamedRef  `json:"work_types"`
		Workers   []models.WorkerRef `json:"workers"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Workers) != 1 || resp.Workers[0].FullName != "Петров Пётр Петрович" {
		t.Fatalf("%+v", resp)
	}
}

type fakeAuth struct{ ip string }

func (f *fakeAuth) Login(_ context.Context, _, _, ip string) (models.AuthResult, error) {
	f.ip = ip
	return models.AuthResult{
		SessionID: "session",
		CSRFToken: "csrf-token",
		ExpiresAt: time.Now().Add(time.Hour),
		User:      models.AuthUser{ID: 1, FullName: "Иванов Иван Иванович", Login: "manager", Role: models.RoleManager, CSRFToken: "csrf-token"},
	}, nil
}

func (f *fakeAuth) Logout(context.Context, string) error { return nil }

type fakeRefs struct{}

func (fakeRefs) List(_ context.Context, role string) (models.ReferenceList, error) {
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

func discardLog() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}
