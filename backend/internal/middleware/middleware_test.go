package middleware

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/models"
)

func TestRequireRole(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	h := RequireRole(models.RoleManager)(next)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatal(rec.Code)
	}

	req := httptest.NewRequest(http.MethodPost, "/", nil)
	req = req.WithContext(models.WithPrincipal(req.Context(), models.Principal{Role: models.RoleWorker}))
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatal(rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodPost, "/", nil)
	req = req.WithContext(models.WithPrincipal(req.Context(), models.Principal{Role: models.RoleManager}))
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatal(rec.Code)
	}
}

func TestCSRF(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	h := CSRF(next)
	principal := models.Principal{CSRFToken: "abc"}

	req := httptest.NewRequest(http.MethodPost, "/", nil)
	req = req.WithContext(models.WithPrincipal(req.Context(), principal))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatal(rec.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/", nil)
	req = req.WithContext(models.WithPrincipal(req.Context(), principal))
	req.Header.Set(models.CSRFHeader, "ab")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatal(rec.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/", nil)
	req = req.WithContext(models.WithPrincipal(req.Context(), principal))
	req.Header.Set(models.CSRFHeader, "abc")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatal(rec.Code)
	}
}

func TestRecover(t *testing.T) {
	h := Recover(slog.New(slog.NewTextHandler(io.Discard, nil)))(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("boom")
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusInternalServerError || !bytesContains(rec.Body.Bytes(), []byte(`"code":"internal_error"`)) {
		t.Fatal(rec.Code, rec.Body.String())
	}
}

func TestAuthenticate(t *testing.T) {
	resolver := resolverFunc(func(_ context.Context, id string) (models.Principal, error) {
		if id != "ok" {
			return models.Principal{}, models.Unauthorized()
		}
		return models.Principal{ID: 7, SessionID: id, Role: models.RoleWorker}, nil
	})
	var got models.Principal
	h := Authenticate(slog.New(slog.NewTextHandler(io.Discard, nil)), resolver)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, _ = models.PrincipalFrom(r.Context())
		w.WriteHeader(http.StatusNoContent)
	}))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatal(rec.Code)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: models.SessionCookieName, Value: "ok"})
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent || got.ID != 7 {
		t.Fatalf("%d %+v", rec.Code, got)
	}
}

type resolverFunc func(context.Context, string) (models.Principal, error)

func (f resolverFunc) Resolve(ctx context.Context, sessionID string) (models.Principal, error) {
	return f(ctx, sessionID)
}

func bytesContains(b, part []byte) bool {
	return len(b) >= len(part) && (string(b) == string(part) || len(part) == 0 || index(b, part) >= 0)
}

func index(b, part []byte) int {
	for i := 0; i+len(part) <= len(b); i++ {
		if string(b[i:i+len(part)]) == string(part) {
			return i
		}
	}
	return -1
}
