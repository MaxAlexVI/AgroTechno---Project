package handler

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/models"
)

type referenceLister interface {
	List(ctx context.Context, role string) (models.ReferenceList, error)
}

// ReferenceHandler отдаёт участки, типы работ и (руководителю) работников.
type ReferenceHandler struct {
	svc referenceLister
	log *slog.Logger
}

func NewReferenceHandler(svc referenceLister, log *slog.Logger) *ReferenceHandler {
	return &ReferenceHandler{svc: svc, log: log}
}

type referencesResponse struct {
	Plots     []models.NamedRef   `json:"plots"`
	WorkTypes []models.NamedRef   `json:"work_types"`
	Workers   *[]models.WorkerRef `json:"workers,omitempty"`
}

func (h *ReferenceHandler) List(w http.ResponseWriter, r *http.Request) {
	principal, ok := models.PrincipalFrom(r.Context())
	if !ok {
		WriteError(h.log, w, models.Unauthorized())
		return
	}
	list, err := h.svc.List(r.Context(), principal.Role)
	if err != nil {
		WriteError(h.log, w, err)
		return
	}
	if list.Plots == nil {
		list.Plots = []models.NamedRef{}
	}
	if list.WorkTypes == nil {
		list.WorkTypes = []models.NamedRef{}
	}
	resp := referencesResponse{Plots: list.Plots, WorkTypes: list.WorkTypes}
	if list.ForManager {
		workers := list.Workers
		if workers == nil {
			workers = []models.WorkerRef{}
		}
		resp.Workers = &workers
	}
	WriteJSON(w, http.StatusOK, resp)
}
