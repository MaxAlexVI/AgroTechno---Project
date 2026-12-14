package handler

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

type healthChecker interface {
	Check(ctx context.Context) error
}

// HealthHandler отвечает 200, только если база данных доступна.
type HealthHandler struct {
	svc healthChecker
	log *slog.Logger
}

func NewHealthHandler(svc healthChecker, log *slog.Logger) *HealthHandler {
	return &HealthHandler{svc: svc, log: log}
}

func (h *HealthHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := h.svc.Check(ctx); err != nil {
		WriteError(h.log, w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
