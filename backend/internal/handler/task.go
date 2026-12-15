package handler

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/models"
)

type taskService interface {
	List(ctx context.Context, principal models.Principal, params models.TaskListParams) (models.TaskList, error)
	Get(ctx context.Context, principal models.Principal, id int) (models.TaskDetail, error)
	Create(ctx context.Context, principal models.Principal, in models.TaskInput) (models.TaskDetail, error)
	Update(ctx context.Context, principal models.Principal, id int, in models.TaskInput) (models.TaskDetail, error)
	Approve(ctx context.Context, principal models.Principal, id int) (models.TaskDetail, error)
	Cancel(ctx context.Context, principal models.Principal, id int, reason *string) (models.TaskDetail, error)
	Start(ctx context.Context, principal models.Principal, id int) (models.TaskDetail, error)
	Complete(ctx context.Context, principal models.Principal, id int, comment *string) (models.TaskDetail, error)
	Summary(ctx context.Context, principal models.Principal, from, to string) (models.Summary, error)
}

// TaskHandler обслуживает задачи, назначения и сводку.
type TaskHandler struct {
	svc taskService
	log *slog.Logger
}

func NewTaskHandler(svc taskService, log *slog.Logger) *TaskHandler {
	return &TaskHandler{svc: svc, log: log}
}

func (h *TaskHandler) List(w http.ResponseWriter, r *http.Request) {
	principal, err := currentPrincipal(r)
	if err != nil {
		WriteError(h.log, w, err)
		return
	}
	query := r.URL.Query()
	list, err := h.svc.List(r.Context(), principal, models.TaskListParams{
		Page:           query.Get("page"),
		PageSize:       query.Get("page_size"),
		Sort:           query.Get("sort"),
		Order:          query.Get("order"),
		Status:         query.Get("status"),
		EmployeeID:     query.Get("employee_id"),
		WorkTypeID:     query.Get("work_type_id"),
		PlotID:         query.Get("plot_id"),
		IsOverdue:      query.Get("is_overdue"),
		MyStatus:       query.Get("my_status"),
		PlannedEndFrom: query.Get("planned_end_from"),
		PlannedEndTo:   query.Get("planned_end_to"),
	})
	if err != nil {
		WriteError(h.log, w, err)
		return
	}
	if list.Items == nil {
		list.Items = []models.TaskListItem{}
	}
	WriteJSON(w, http.StatusOK, list)
}

func (h *TaskHandler) Get(w http.ResponseWriter, r *http.Request) {
	principal, err := currentPrincipal(r)
	if err != nil {
		WriteError(h.log, w, err)
		return
	}
	id, err := pathID(r)
	if err != nil {
		WriteError(h.log, w, err)
		return
	}
	detail, err := h.svc.Get(r.Context(), principal, id)
	if err != nil {
		WriteError(h.log, w, err)
		return
	}
	WriteJSON(w, http.StatusOK, detail)
}

func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	principal, err := currentPrincipal(r)
	if err != nil {
		WriteError(h.log, w, err)
		return
	}
	var body taskWriteBody
	if err := decodeJSON(r, &body); err != nil {
		WriteError(h.log, w, err)
		return
	}
	detail, err := h.svc.Create(r.Context(), principal, body.input(false))
	if err != nil {
		WriteError(h.log, w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, detail)
}

func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
	principal, err := currentPrincipal(r)
	if err != nil {
		WriteError(h.log, w, err)
		return
	}
	id, err := pathID(r)
	if err != nil {
		WriteError(h.log, w, err)
		return
	}
	var body taskUpdateBody
	if err := decodeJSON(r, &body); err != nil {
		WriteError(h.log, w, err)
		return
	}
	detail, err := h.svc.Update(r.Context(), principal, id, body.input())
	if err != nil {
		WriteError(h.log, w, err)
		return
	}
	WriteJSON(w, http.StatusOK, detail)
}

func (h *TaskHandler) Approve(w http.ResponseWriter, r *http.Request) {
	h.withTask(w, r, func(principal models.Principal, id int) (models.TaskDetail, error) {
		if err := decodeJSONOptional(r, &struct{}{}); err != nil {
			return models.TaskDetail{}, err
		}
		return h.svc.Approve(r.Context(), principal, id)
	})
}

func (h *TaskHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	h.withTask(w, r, func(principal models.Principal, id int) (models.TaskDetail, error) {
		var body struct {
			Reason *string `json:"reason"`
		}
		if err := decodeJSONOptional(r, &body); err != nil {
			return models.TaskDetail{}, err
		}
		return h.svc.Cancel(r.Context(), principal, id, body.Reason)
	})
}

func (h *TaskHandler) Start(w http.ResponseWriter, r *http.Request) {
	h.withTask(w, r, func(principal models.Principal, id int) (models.TaskDetail, error) {
		if err := decodeJSONOptional(r, &struct{}{}); err != nil {
			return models.TaskDetail{}, err
		}
		return h.svc.Start(r.Context(), principal, id)
	})
}

func (h *TaskHandler) Complete(w http.ResponseWriter, r *http.Request) {
	h.withTask(w, r, func(principal models.Principal, id int) (models.TaskDetail, error) {
		var body struct {
			Comment *string `json:"comment"`
		}
		if err := decodeJSONOptional(r, &body); err != nil {
			return models.TaskDetail{}, err
		}
		return h.svc.Complete(r.Context(), principal, id, body.Comment)
	})
}

func (h *TaskHandler) Summary(w http.ResponseWriter, r *http.Request) {
	principal, err := currentPrincipal(r)
	if err != nil {
		WriteError(h.log, w, err)
		return
	}
	summary, err := h.svc.Summary(r.Context(), principal, r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	if err != nil {
		WriteError(h.log, w, err)
		return
	}
	WriteJSON(w, http.StatusOK, summary)
}

func (h *TaskHandler) withTask(w http.ResponseWriter, r *http.Request, fn func(models.Principal, int) (models.TaskDetail, error)) {
	principal, err := currentPrincipal(r)
	if err != nil {
		WriteError(h.log, w, err)
		return
	}
	id, err := pathID(r)
	if err != nil {
		WriteError(h.log, w, err)
		return
	}
	detail, err := fn(principal, id)
	if err != nil {
		WriteError(h.log, w, err)
		return
	}
	WriteJSON(w, http.StatusOK, detail)
}

type taskWriteBody struct {
	Title        string  `json:"title"`
	Description  *string `json:"description"`
	PlotID       int     `json:"plot_id"`
	WorkTypeID   int     `json:"work_type_id"`
	PlannedStart string  `json:"planned_start_date"`
	PlannedEnd   string  `json:"planned_end_date"`
	AssigneeIDs  []int   `json:"assignee_ids"`
}

func (b taskWriteBody) input(hasVersion bool) models.TaskInput {
	description := ""
	if b.Description != nil {
		description = *b.Description
	}
	ids := b.AssigneeIDs
	if ids == nil {
		ids = []int{}
	}
	return models.TaskInput{
		Title:        b.Title,
		Description:  description,
		PlotID:       b.PlotID,
		WorkTypeID:   b.WorkTypeID,
		PlannedStart: b.PlannedStart,
		PlannedEnd:   b.PlannedEnd,
		AssigneeIDs:  ids,
		HasVersion:   hasVersion,
	}
}

type taskUpdateBody struct {
	taskWriteBody
	Version *int `json:"version"`
}

func (b taskUpdateBody) input() models.TaskInput {
	in := b.taskWriteBody.input(b.Version != nil)
	if b.Version != nil {
		in.Version = *b.Version
	}
	return in
}

func currentPrincipal(r *http.Request) (models.Principal, error) {
	principal, ok := models.PrincipalFrom(r.Context())
	if !ok {
		return models.Principal{}, models.Unauthorized()
	}
	return principal, nil
}

func pathID(r *http.Request) (int, error) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		return 0, models.NotFound()
	}
	return id, nil
}
