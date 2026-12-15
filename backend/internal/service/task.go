package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/models"
	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/repository"
)

// TaskService хранит правила задач, назначений, истории и сводки.
type TaskService struct {
	store *repository.Store
	clock Clock
	loc   *time.Location
}

func NewTaskService(store *repository.Store, clock Clock, loc *time.Location) *TaskService {
	if clock == nil {
		clock = SystemClock{}
	}
	if loc == nil {
		loc = time.UTC
	}
	return &TaskService{store: store, clock: clock, loc: loc}
}

func (s *TaskService) List(ctx context.Context, principal models.Principal, params models.TaskListParams) (models.TaskList, error) {
	if principal.Role != models.RoleManager && principal.Role != models.RoleWorker {
		return models.TaskList{}, models.Forbidden()
	}
	filter, err := parseList(principal.Role, params)
	if err != nil {
		return models.TaskList{}, err
	}
	now := s.clock.Now()
	filter.ViewerID = principal.ID
	filter.Today = TodayIn(now, s.loc)
	rows, total, err := s.store.ListTasks(ctx, filter)
	if err != nil {
		return models.TaskList{}, fmt.Errorf("список задач: %w", err)
	}
	items := make([]models.TaskListItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, toListItem(row, filter.Today, principal.Role == models.RoleWorker))
	}
	return models.TaskList{
		Items:    items,
		Page:     filter.Page,
		PageSize: filter.Limit,
		Total:    total,
	}, nil
}

func (s *TaskService) Get(ctx context.Context, principal models.Principal, id int) (models.TaskDetail, error) {
	if principal.Role != models.RoleManager && principal.Role != models.RoleWorker {
		return models.TaskDetail{}, models.Forbidden()
	}
	detail, err := s.present(ctx, s.store.Pool(), id, principal, TodayIn(s.clock.Now(), s.loc))
	if err != nil {
		return models.TaskDetail{}, s.unwrap(err)
	}
	return detail, nil
}

func (s *TaskService) Create(ctx context.Context, principal models.Principal, in models.TaskInput) (models.TaskDetail, error) {
	if principal.Role != models.RoleManager {
		return models.TaskDetail{}, models.Forbidden()
	}
	task, err := normalizeTask(in, false)
	if err != nil {
		return models.TaskDetail{}, err
	}
	if err := s.ensureRefs(ctx, task.PlotID, task.WorkTypeID); err != nil {
		return models.TaskDetail{}, err
	}
	if err := s.ensureWorkers(ctx, task.AssigneeIDs); err != nil {
		return models.TaskDetail{}, err
	}
	now := s.clock.Now()
	today := TodayIn(now, s.loc)
	var detail models.TaskDetail
	err = s.store.InTx(ctx, func(q repository.Querier) error {
		id, err := s.store.InsertTask(ctx, q, repository.NewTask{
			Title:        task.Title,
			Description:  nullableText(task.Description),
			PlotID:       task.PlotID,
			WorkTypeID:   task.WorkTypeID,
			PlannedStart: models.FormatDate(task.Start),
			PlannedEnd:   models.FormatDate(task.End),
			CreatedBy:    principal.ID,
			At:           now,
		})
		if err != nil {
			return err
		}
		payload, err := jsonText(createdSnapshot(task))
		if err != nil {
			return err
		}
		if err := s.store.AddHistory(ctx, q, models.HistoryWrite{
			TaskID: id, EventType: models.EventTaskCreated, NewValue: &payload, AuthorID: principal.ID, At: now,
		}); err != nil {
			return err
		}
		for _, employeeID := range task.AssigneeIDs {
			assignmentID, err := s.store.AddAssignment(ctx, q, id, employeeID, now)
			if err != nil {
				return err
			}
			if err := s.store.AddHistory(ctx, q, models.HistoryWrite{
				TaskID:       id,
				AssignmentID: &assignmentID,
				EventType:    models.EventAssigneeAdded,
				NewValue:     idText(employeeID),
				AuthorID:     principal.ID,
				At:           now,
			}); err != nil {
				return err
			}
		}
		detail, err = s.present(ctx, q, id, principal, today)
		return err
	})
	if err != nil {
		return models.TaskDetail{}, s.unwrap(err)
	}
	return detail, nil
}

func (s *TaskService) Update(ctx context.Context, principal models.Principal, id int, in models.TaskInput) (models.TaskDetail, error) {
	if principal.Role != models.RoleManager {
		return models.TaskDetail{}, models.Forbidden()
	}
	task, err := normalizeTask(in, true)
	if err != nil {
		return models.TaskDetail{}, err
	}
	if err := s.ensureRefs(ctx, task.PlotID, task.WorkTypeID); err != nil {
		return models.TaskDetail{}, err
	}
	if err := s.ensureWorkers(ctx, task.AssigneeIDs); err != nil {
		return models.TaskDetail{}, err
	}
	now := s.clock.Now()
	today := TodayIn(now, s.loc)
	var detail models.TaskDetail
	err = s.store.InTx(ctx, func(q repository.Querier) error {
		locked, err := s.store.LockTask(ctx, q, id)
		if err != nil {
			return err
		}
		if models.IsFinalTask(locked.Status) {
			return models.TaskFinalized()
		}
		if locked.Version != task.Version {
			return models.VersionConflict()
		}
		rows, err := s.store.ListAssignments(ctx, q, id, false)
		if err != nil {
			return err
		}
		plan, err := PlanAssignees(statesOf(rows), task.AssigneeIDs)
		if err != nil {
			return err
		}
		before, after := taskFieldChanges(locked, task)
		if len(before) > 0 {
			oldJSON, newJSON, err := pairJSON(before, after)
			if err != nil {
				return err
			}
			if err := s.store.AddHistory(ctx, q, models.HistoryWrite{
				TaskID: id, EventType: models.EventTaskUpdated, OldValue: &oldJSON, NewValue: &newJSON, AuthorID: principal.ID, At: now,
			}); err != nil {
				return err
			}
		}
		for _, removed := range plan.Remove {
			if err := s.store.DeactivateAssignment(ctx, q, removed.ID, now); err != nil {
				return err
			}
			assignmentID := removed.ID
			if err := s.store.AddHistory(ctx, q, models.HistoryWrite{
				TaskID:       id,
				AssignmentID: &assignmentID,
				EventType:    models.EventAssigneeRemoved,
				OldValue:     idText(removed.EmployeeID),
				AuthorID:     principal.ID,
				At:           now,
			}); err != nil {
				return err
			}
		}
		for _, employeeID := range plan.Add {
			assignmentID, err := s.store.AddAssignment(ctx, q, id, employeeID, now)
			if err != nil {
				return err
			}
			if err := s.store.AddHistory(ctx, q, models.HistoryWrite{
				TaskID:       id,
				AssignmentID: &assignmentID,
				EventType:    models.EventAssigneeAdded,
				NewValue:     idText(employeeID),
				AuthorID:     principal.ID,
				At:           now,
			}); err != nil {
				return err
			}
		}
		next := RecalculateStatus(StatusesAfterPlan(statesOf(rows), plan))
		if next != locked.Status {
			previous := locked.Status
			if err := s.store.AddHistory(ctx, q, models.HistoryWrite{
				TaskID: id, EventType: models.EventStatusChanged, OldValue: &previous, NewValue: &next, AuthorID: principal.ID, At: now,
			}); err != nil {
				return err
			}
		}
		if err := s.store.UpdateTask(ctx, q, repository.TaskPatch{
			ID:           id,
			Title:        task.Title,
			Description:  nullableText(task.Description),
			PlotID:       task.PlotID,
			WorkTypeID:   task.WorkTypeID,
			PlannedStart: models.FormatDate(task.Start),
			PlannedEnd:   models.FormatDate(task.End),
			Status:       next,
			At:           now,
		}); err != nil {
			return err
		}
		detail, err = s.present(ctx, q, id, principal, today)
		return err
	})
	if err != nil {
		return models.TaskDetail{}, s.unwrap(err)
	}
	return detail, nil
}

func (s *TaskService) Approve(ctx context.Context, principal models.Principal, id int) (models.TaskDetail, error) {
	if principal.Role != models.RoleManager {
		return models.TaskDetail{}, models.Forbidden()
	}
	return s.finish(ctx, principal, id, func(q repository.Querier, locked models.TaskRecord, now time.Time) error {
		if locked.Status != models.TaskPendingApproval {
			return models.InvalidState()
		}
		if err := s.store.ApproveTask(ctx, q, id, principal.ID, now); err != nil {
			return err
		}
		previous := locked.Status
		done := models.TaskDone
		return s.store.AddHistory(ctx, q, models.HistoryWrite{
			TaskID: id, EventType: models.EventTaskApproved, OldValue: &previous, NewValue: &done, AuthorID: principal.ID, At: now,
		})
	})
}

func (s *TaskService) Cancel(ctx context.Context, principal models.Principal, id int, reason *string) (models.TaskDetail, error) {
	if principal.Role != models.RoleManager {
		return models.TaskDetail{}, models.Forbidden()
	}
	stored, err := validateOptional(reason, 500, "reason", "Причина не должна превышать 500 символов")
	if err != nil {
		return models.TaskDetail{}, err
	}
	return s.finish(ctx, principal, id, func(q repository.Querier, locked models.TaskRecord, now time.Time) error {
		if err := s.store.CancelTask(ctx, q, id, principal.ID, now, stored); err != nil {
			return err
		}
		previous := locked.Status
		cancelled := models.TaskCancelled
		return s.store.AddHistory(ctx, q, models.HistoryWrite{
			TaskID: id, EventType: models.EventTaskCancelled, OldValue: &previous, NewValue: &cancelled, AuthorID: principal.ID, At: now,
		})
	})
}

func (s *TaskService) Start(ctx context.Context, principal models.Principal, id int) (models.TaskDetail, error) {
	return s.transition(ctx, principal, id, models.AssignmentNotStarted, models.AssignmentInProgress, models.EventAssignmentStarted, nil)
}

func (s *TaskService) Complete(ctx context.Context, principal models.Principal, id int, comment *string) (models.TaskDetail, error) {
	if principal.Role != models.RoleWorker {
		return models.TaskDetail{}, models.Forbidden()
	}
	stored, err := validateOptional(comment, 1000, "comment", "Комментарий не должен превышать 1000 символов")
	if err != nil {
		return models.TaskDetail{}, err
	}
	return s.transition(ctx, principal, id, models.AssignmentInProgress, models.AssignmentCompleted, models.EventAssignmentCompleted, stored)
}

func (s *TaskService) Summary(ctx context.Context, principal models.Principal, fromRaw, toRaw string) (models.Summary, error) {
	if principal.Role != models.RoleManager {
		return models.Summary{}, models.Forbidden()
	}
	today := TodayIn(s.clock.Now(), s.loc)
	from, to, start, end, err := SummaryBounds(fromRaw, toRaw, today, s.loc)
	if err != nil {
		return models.Summary{}, err
	}
	counts, overdue, approved, err := s.store.Summary(ctx, models.FormatDate(today), start, end)
	if err != nil {
		return models.Summary{}, fmt.Errorf("сводка: %w", err)
	}
	return models.Summary{
		Period:           models.SummaryPeriod{From: from, To: to},
		ByStatus:         counts,
		Overdue:          overdue,
		ApprovedInPeriod: approved,
	}, nil
}

func (s *TaskService) finish(ctx context.Context, principal models.Principal, id int, apply func(repository.Querier, models.TaskRecord, time.Time) error) (models.TaskDetail, error) {
	now := s.clock.Now()
	today := TodayIn(now, s.loc)
	var detail models.TaskDetail
	err := s.store.InTx(ctx, func(q repository.Querier) error {
		locked, err := s.store.LockTask(ctx, q, id)
		if err != nil {
			return err
		}
		if models.IsFinalTask(locked.Status) {
			return models.TaskFinalized()
		}
		if err := apply(q, locked, now); err != nil {
			return err
		}
		detail, err = s.present(ctx, q, id, principal, today)
		return err
	})
	if err != nil {
		return models.TaskDetail{}, s.unwrap(err)
	}
	return detail, nil
}

func (s *TaskService) transition(ctx context.Context, principal models.Principal, id int, fromStatus, toStatus, eventType string, comment *string) (models.TaskDetail, error) {
	if principal.Role != models.RoleWorker {
		return models.TaskDetail{}, models.Forbidden()
	}
	now := s.clock.Now()
	today := TodayIn(now, s.loc)
	var detail models.TaskDetail
	err := s.store.InTx(ctx, func(q repository.Querier) error {
		locked, err := s.store.LockTask(ctx, q, id)
		if err != nil {
			return err
		}
		rows, err := s.store.ListAssignments(ctx, q, id, false)
		if err != nil {
			return err
		}
		current, ok := findActive(rows, principal.ID)
		if !ok {
			return models.NotFound()
		}
		if models.IsFinalTask(locked.Status) {
			return models.TaskFinalized()
		}
		if current.Status != fromStatus {
			return models.InvalidState()
		}
		if toStatus == models.AssignmentCompleted {
			err = s.store.MarkCompleted(ctx, q, current.ID, now, comment)
		} else {
			err = s.store.MarkStarted(ctx, q, current.ID, now)
		}
		if err != nil {
			return err
		}
		assignmentID := current.ID
		if err := s.store.AddHistory(ctx, q, models.HistoryWrite{
			TaskID:       id,
			AssignmentID: &assignmentID,
			EventType:    eventType,
			OldValue:     &fromStatus,
			NewValue:     &toStatus,
			AuthorID:     principal.ID,
			At:           now,
		}); err != nil {
			return err
		}
		statuses := make([]string, 0, len(rows))
		for _, row := range rows {
			if !row.IsActive {
				continue
			}
			if row.ID == current.ID {
				statuses = append(statuses, toStatus)
				continue
			}
			statuses = append(statuses, row.Status)
		}
		next := RecalculateStatus(statuses)
		if next != locked.Status {
			previous := locked.Status
			if err := s.store.AddHistory(ctx, q, models.HistoryWrite{
				TaskID: id, EventType: models.EventStatusChanged, OldValue: &previous, NewValue: &next, AuthorID: principal.ID, At: now,
			}); err != nil {
				return err
			}
		}
		if err := s.store.TouchTask(ctx, q, id, next, now); err != nil {
			return err
		}
		detail, err = s.present(ctx, q, id, principal, today)
		return err
	})
	if err != nil {
		return models.TaskDetail{}, s.unwrap(err)
	}
	return detail, nil
}

func (s *TaskService) present(ctx context.Context, q repository.Querier, id int, viewer models.Principal, today time.Time) (models.TaskDetail, error) {
	workerID := 0
	if viewer.Role == models.RoleWorker {
		workerID = viewer.ID
	}
	rec, err := s.store.LoadTask(ctx, q, id, workerID)
	if err != nil {
		return models.TaskDetail{}, err
	}
	hideRemoved := workerID != 0
	assignments, err := s.store.ListAssignments(ctx, q, id, hideRemoved)
	if err != nil {
		return models.TaskDetail{}, err
	}
	history, err := s.store.ListHistory(ctx, q, id, hideRemoved)
	if err != nil {
		return models.TaskDetail{}, err
	}
	return toDetail(rec, assignments, history, today), nil
}

func (s *TaskService) ensureRefs(ctx context.Context, plotID, workTypeID int) error {
	okPlot, err := s.store.PlotExists(ctx, plotID)
	if err != nil {
		return err
	}
	okWork, err := s.store.WorkTypeExists(ctx, workTypeID)
	if err != nil {
		return err
	}
	fields := map[string]string{}
	if !okPlot {
		fields["plot_id"] = "Участок не найден"
	}
	if !okWork {
		fields["work_type_id"] = "Тип работы не найден"
	}
	if len(fields) > 0 {
		return models.Validation(fields)
	}
	return nil
}

func (s *TaskService) ensureWorkers(ctx context.Context, ids []int) error {
	for _, id := range ids {
		if id <= 0 {
			return models.InvalidAssignee()
		}
	}
	ok, err := s.store.AreWorkers(ctx, ids)
	if err != nil {
		return err
	}
	if !ok {
		return models.InvalidAssignee()
	}
	return nil
}

func (s *TaskService) unwrap(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, repository.ErrNotFound) {
		return models.NotFound()
	}
	if errors.Is(err, repository.ErrAssigneeTaken) {
		return models.AssigneePreviouslyRemoved()
	}
	if errors.Is(err, repository.ErrStateRejected) {
		return models.InvalidState()
	}
	if errors.Is(err, repository.ErrBadReference) {
		return models.Validation(map[string]string{
			"plot_id":      "Участок или тип работы не найден",
			"work_type_id": "Участок или тип работы не найден",
		})
	}
	var app *models.AppError
	if errors.As(err, &app) {
		return err
	}
	return err
}

func toListItem(row models.TaskListRow, today time.Time, worker bool) models.TaskListItem {
	item := models.TaskListItem{
		ID:           row.ID,
		Title:        row.Title,
		Plot:         models.NamedRef{ID: row.PlotID, Name: row.PlotName},
		WorkType:     models.NamedRef{ID: row.WorkTypeID, Name: row.WorkTypeName},
		PlannedStart: models.Date(row.PlannedStart),
		PlannedEnd:   models.Date(row.PlannedEnd),
		Status:       row.Status,
		Kind:         KindOf(row.Total),
		IsOverdue:    IsOverdue(row.Status, row.PlannedEnd, today),
		Progress:     models.Progress{Completed: row.Completed, Total: row.Total},
	}
	if worker {
		item.MyStatus = row.MyStatus
	}
	return item
}

func toDetail(rec models.TaskRecord, assignments []models.AssignmentRecord, history []models.HistoryRecord, today time.Time) models.TaskDetail {
	start, end := ActualTimes(rec.Status, assignments)
	progress := ProgressOf(assignments)
	detail := models.TaskDetail{
		ID:           rec.ID,
		Title:        rec.Title,
		Description:  rec.Description,
		Plot:         models.NamedRef{ID: rec.PlotID, Name: rec.PlotName},
		WorkType:     models.NamedRef{ID: rec.WorkTypeID, Name: rec.WorkTypeName},
		PlannedStart: models.Date(rec.PlannedStart),
		PlannedEnd:   models.Date(rec.PlannedEnd),
		ActualStart:  tsPtr(start),
		ActualEnd:    tsPtr(end),
		Status:       rec.Status,
		Kind:         KindOf(progress.Total),
		IsOverdue:    IsOverdue(rec.Status, rec.PlannedEnd, today),
		Progress:     progress,
		Version:      rec.Version,
		CreatedBy:    models.PersonRef{ID: rec.CreatedBy, FullName: rec.CreatedByName},
		ApprovedAt:   tsPtr(rec.ApprovedAt),
		ApprovedBy:   personPtr(rec.ApprovedBy, rec.ApprovedByName),
		CancelledAt:  tsPtr(rec.CancelledAt),
		CancelledBy:  personPtr(rec.CancelledBy, rec.CancelledByName),
		CancelReason: rec.CancelReason,
		Assignments:  make([]models.Assignment, 0, len(assignments)),
		History:      make([]models.HistoryEvent, 0, len(history)),
	}
	for _, assignment := range assignments {
		detail.Assignments = append(detail.Assignments, models.Assignment{
			ID:          assignment.ID,
			Employee:    models.PersonRef{ID: assignment.EmployeeID, FullName: assignment.EmployeeName},
			Status:      assignment.Status,
			StartedAt:   tsPtr(assignment.StartedAt),
			CompletedAt: tsPtr(assignment.CompletedAt),
			Comment:     assignment.Comment,
			IsActive:    assignment.IsActive,
			RemovedAt:   tsPtr(assignment.RemovedAt),
		})
	}
	for _, event := range history {
		detail.History = append(detail.History, models.HistoryEvent{
			ID:           event.ID,
			EventType:    event.EventType,
			AssignmentID: event.AssignmentID,
			OldValue:     event.OldValue,
			NewValue:     event.NewValue,
			Author:       models.PersonRef{ID: event.AuthorID, FullName: event.AuthorName},
			CreatedAt:    models.Timestamp(event.CreatedAt),
		})
	}
	return detail
}

func statesOf(rows []models.AssignmentRecord) []models.AssignmentState {
	states := make([]models.AssignmentState, len(rows))
	for i, row := range rows {
		states[i] = models.AssignmentState{
			ID:         row.ID,
			EmployeeID: row.EmployeeID,
			Status:     row.Status,
			IsActive:   row.IsActive,
		}
	}
	return states
}

func findActive(rows []models.AssignmentRecord, employeeID int) (models.AssignmentRecord, bool) {
	for _, row := range rows {
		if row.IsActive && row.EmployeeID == employeeID {
			return row, true
		}
	}
	return models.AssignmentRecord{}, false
}

func taskFieldChanges(old models.TaskRecord, next normalizedTask) (map[string]any, map[string]any) {
	before := map[string]any{}
	after := map[string]any{}
	if old.Title != next.Title {
		before["title"] = old.Title
		after["title"] = next.Title
	}
	if old.Description != next.Description {
		before["description"] = old.Description
		after["description"] = next.Description
	}
	if old.PlotID != next.PlotID {
		before["plot_id"] = old.PlotID
		after["plot_id"] = next.PlotID
	}
	if old.WorkTypeID != next.WorkTypeID {
		before["work_type_id"] = old.WorkTypeID
		after["work_type_id"] = next.WorkTypeID
	}
	if models.FormatDate(old.PlannedStart) != models.FormatDate(next.Start) {
		before["planned_start_date"] = models.FormatDate(old.PlannedStart)
		after["planned_start_date"] = models.FormatDate(next.Start)
	}
	if models.FormatDate(old.PlannedEnd) != models.FormatDate(next.End) {
		before["planned_end_date"] = models.FormatDate(old.PlannedEnd)
		after["planned_end_date"] = models.FormatDate(next.End)
	}
	return before, after
}

type createdBody struct {
	Title        string `json:"title"`
	Description  string `json:"description"`
	PlotID       int    `json:"plot_id"`
	WorkTypeID   int    `json:"work_type_id"`
	PlannedStart string `json:"planned_start_date"`
	PlannedEnd   string `json:"planned_end_date"`
	AssigneeIDs  []int  `json:"assignee_ids"`
}

func createdSnapshot(task normalizedTask) createdBody {
	return createdBody{
		Title:        task.Title,
		Description:  task.Description,
		PlotID:       task.PlotID,
		WorkTypeID:   task.WorkTypeID,
		PlannedStart: models.FormatDate(task.Start),
		PlannedEnd:   models.FormatDate(task.End),
		AssigneeIDs:  task.AssigneeIDs,
	}
}

func pairJSON(before, after map[string]any) (string, string, error) {
	oldJSON, err := jsonText(before)
	if err != nil {
		return "", "", err
	}
	newJSON, err := jsonText(after)
	if err != nil {
		return "", "", err
	}
	return oldJSON, newJSON, nil
}

func jsonText(v any) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return "", fmt.Errorf("сериализация истории: %w", err)
	}
	return strings.TrimSpace(buf.String()), nil
}

func nullableText(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func idText(id int) *string {
	text := strconv.Itoa(id)
	return &text
}

func tsPtr(value *time.Time) *models.Timestamp {
	if value == nil {
		return nil
	}
	stamp := models.Timestamp(*value)
	return &stamp
}

func personPtr(id *int, name *string) *models.PersonRef {
	if id == nil {
		return nil
	}
	fullName := ""
	if name != nil {
		fullName = *name
	}
	return &models.PersonRef{ID: *id, FullName: fullName}
}
