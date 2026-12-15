package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/models"
)

// TaskListFilter — уже проверенные условия списка. Sort принадлежит белому списку.
type TaskListFilter struct {
	ViewerID       int
	WorkerOnly     bool
	Status         string
	EmployeeID     int
	HasEmployee    bool
	WorkTypeID     int
	HasWorkType    bool
	PlotID         int
	HasPlot        bool
	Overdue        *bool
	MyStatus       string
	PlannedEndFrom *time.Time
	PlannedEndTo   *time.Time
	Today          time.Time
	Sort           string
	Desc           bool
	Page           int
	Limit          int
	Offset         int
}

// NewTask — данные вставки задачи.
type NewTask struct {
	Title        string
	Description  *string
	PlotID       int
	WorkTypeID   int
	PlannedStart string
	PlannedEnd   string
	CreatedBy    int
	At           time.Time
}

// TaskPatch — поля, которые PUT записывает вместе с новым общим статусом.
type TaskPatch struct {
	ID           int
	Title        string
	Description  *string
	PlotID       int
	WorkTypeID   int
	PlannedStart string
	PlannedEnd   string
	Status       string
	At           time.Time
}

func (s *Store) PlotExists(ctx context.Context, id int) (bool, error) {
	var ok bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM plots WHERE id = $1)`, id).Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("проверка участка: %w", err)
	}
	return ok, nil
}

func (s *Store) WorkTypeExists(ctx context.Context, id int) (bool, error) {
	var ok bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM work_types WHERE id = $1)`, id).Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("проверка типа работы: %w", err)
	}
	return ok, nil
}

func (s *Store) AreWorkers(ctx context.Context, ids []int) (bool, error) {
	if len(ids) == 0 {
		return false, nil
	}
	args := make([]any, 0, len(ids)+1)
	args = append(args, models.RoleWorker)
	placeholders := make([]string, len(ids))
	for i, id := range ids {
		args = append(args, id)
		placeholders[i] = fmt.Sprintf("$%d", i+2)
	}
	query := fmt.Sprintf(`
		SELECT COUNT(*)
		FROM employees e
		JOIN roles r ON r.id = e.role_id
		WHERE r.code = $1 AND e.id IN (%s)`, strings.Join(placeholders, ", "))
	var n int
	if err := s.pool.QueryRow(ctx, query, args...).Scan(&n); err != nil {
		return false, fmt.Errorf("проверка работников: %w", err)
	}
	return n == len(ids), nil
}

func (s *Store) LockTask(ctx context.Context, q Querier, id int) (models.TaskRecord, error) {
	row := q.QueryRow(ctx, `
		SELECT id, title, COALESCE(description, ''), plot_id, work_type_id,
		       planned_start_date, planned_end_date, status, version,
		       created_by, created_at, updated_at,
		       approved_at, approved_by, cancelled_at, cancelled_by, cancel_reason
		FROM tasks
		WHERE id = $1
		FOR UPDATE`, id)
	return scanLocked(row)
}

func (s *Store) LoadTask(ctx context.Context, q Querier, id, workerID int) (models.TaskRecord, error) {
	row := q.QueryRow(ctx, `
		SELECT t.id, t.title, COALESCE(t.description, ''),
		       t.plot_id, p.name, t.work_type_id, wt.name,
		       t.planned_start_date, t.planned_end_date, t.status, t.version,
		       t.created_by, cb.full_name, t.created_at, t.updated_at,
		       t.approved_at, t.approved_by, ab.full_name,
		       t.cancelled_at, t.cancelled_by, xb.full_name, t.cancel_reason
		FROM tasks t
		JOIN plots p ON p.id = t.plot_id
		JOIN work_types wt ON wt.id = t.work_type_id
		JOIN employees cb ON cb.id = t.created_by
		LEFT JOIN employees ab ON ab.id = t.approved_by
		LEFT JOIN employees xb ON xb.id = t.cancelled_by
		WHERE t.id = $1
		  AND ($2 = 0 OR EXISTS (
		        SELECT 1 FROM task_assignments a
		        WHERE a.task_id = t.id AND a.employee_id = $2 AND a.is_active
		      ))`, id, workerID)
	return scanDetail(row)
}

func (s *Store) ListAssignments(ctx context.Context, q Querier, taskID int, activeOnly bool) ([]models.AssignmentRecord, error) {
	rows, err := q.Query(ctx, `
		SELECT a.id, a.employee_id, e.full_name, a.status, a.started_at, a.completed_at,
		       a.comment, a.is_active, a.removed_at
		FROM task_assignments a
		JOIN employees e ON e.id = a.employee_id
		WHERE a.task_id = $1
		  AND (NOT $2 OR a.is_active)
		ORDER BY a.is_active DESC, a.id`, taskID, activeOnly)
	if err != nil {
		return nil, fmt.Errorf("список назначений: %w", err)
	}
	defer rows.Close()

	items := []models.AssignmentRecord{}
	for rows.Next() {
		var item models.AssignmentRecord
		if err := rows.Scan(
			&item.ID, &item.EmployeeID, &item.EmployeeName, &item.Status,
			&item.StartedAt, &item.CompletedAt, &item.Comment, &item.IsActive, &item.RemovedAt,
		); err != nil {
			return nil, fmt.Errorf("чтение назначения: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("список назначений: %w", err)
	}
	return items, nil
}

func (s *Store) ListHistory(ctx context.Context, q Querier, taskID int, hideInactive bool) ([]models.HistoryRecord, error) {
	rows, err := q.Query(ctx, `
		SELECT h.id, h.event_type, h.assignment_id, h.old_value, h.new_value,
		       h.author_id, e.full_name, h.created_at
		FROM task_history h
		JOIN employees e ON e.id = h.author_id
		WHERE h.task_id = $1
		  AND (
		    NOT $2
		    OR h.assignment_id IS NULL
		    OR EXISTS (
		      SELECT 1 FROM task_assignments a
		      WHERE a.id = h.assignment_id AND a.is_active
		    )
		  )
		ORDER BY h.created_at, h.id`, taskID, hideInactive)
	if err != nil {
		return nil, fmt.Errorf("история задачи: %w", err)
	}
	defer rows.Close()

	items := []models.HistoryRecord{}
	for rows.Next() {
		var item models.HistoryRecord
		if err := rows.Scan(
			&item.ID, &item.EventType, &item.AssignmentID, &item.OldValue, &item.NewValue,
			&item.AuthorID, &item.AuthorName, &item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("чтение истории: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("история задачи: %w", err)
	}
	return items, nil
}

func (s *Store) InsertTask(ctx context.Context, q Querier, task NewTask) (int, error) {
	var id int
	err := q.QueryRow(ctx, `
		INSERT INTO tasks (
			title, description, plot_id, work_type_id,
			planned_start_date, planned_end_date,
			status, version, created_by, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5::date, $6::date, $7, 1, $8, $9, $9)
		RETURNING id`,
		task.Title, task.Description, task.PlotID, task.WorkTypeID,
		task.PlannedStart, task.PlannedEnd,
		models.TaskNotStarted, task.CreatedBy, task.At,
	).Scan(&id)
	if err != nil {
		return 0, writeErr("создание задачи", err)
	}
	return id, nil
}

func (s *Store) UpdateTask(ctx context.Context, q Querier, patch TaskPatch) error {
	tag, err := q.Exec(ctx, `
		UPDATE tasks SET
			title = $2,
			description = $3,
			plot_id = $4,
			work_type_id = $5,
			planned_start_date = $6::date,
			planned_end_date = $7::date,
			status = $8,
			version = version + 1,
			updated_at = $9
		WHERE id = $1`,
		patch.ID, patch.Title, patch.Description, patch.PlotID, patch.WorkTypeID,
		patch.PlannedStart, patch.PlannedEnd, patch.Status, patch.At,
	)
	if err != nil {
		return writeErr("обновление задачи", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) TouchTask(ctx context.Context, q Querier, id int, status string, at time.Time) error {
	tag, err := q.Exec(ctx, `
		UPDATE tasks
		SET status = $2, version = version + 1, updated_at = $3
		WHERE id = $1`, id, status, at)
	if err != nil {
		return writeErr("обновление статуса задачи", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) ApproveTask(ctx context.Context, q Querier, id, approverID int, at time.Time) error {
	tag, err := q.Exec(ctx, `
		UPDATE tasks SET
			status = $4,
			approved_at = $2,
			approved_by = $3,
			version = version + 1,
			updated_at = $2
		WHERE id = $1`, id, at, approverID, models.TaskDone)
	if err != nil {
		return writeErr("подтверждение задачи", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) CancelTask(ctx context.Context, q Querier, id, cancellerID int, at time.Time, reason *string) error {
	tag, err := q.Exec(ctx, `
		UPDATE tasks SET
			status = $5,
			cancelled_at = $2,
			cancelled_by = $3,
			cancel_reason = $4,
			version = version + 1,
			updated_at = $2
		WHERE id = $1`, id, at, cancellerID, reason, models.TaskCancelled)
	if err != nil {
		return writeErr("отмена задачи", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) AddAssignment(ctx context.Context, q Querier, taskID, employeeID int, at time.Time) (int, error) {
	var id int
	err := q.QueryRow(ctx, `
		INSERT INTO task_assignments (task_id, employee_id, status, assigned_at, is_active)
		VALUES ($1, $2, $3, $4, true)
		RETURNING id`, taskID, employeeID, models.AssignmentNotStarted, at).Scan(&id)
	if err != nil {
		return 0, writeErr("добавление исполнителя", err)
	}
	return id, nil
}

func (s *Store) DeactivateAssignment(ctx context.Context, q Querier, id int, at time.Time) error {
	tag, err := q.Exec(ctx, `
		UPDATE task_assignments
		SET is_active = false, removed_at = $2
		WHERE id = $1 AND is_active`, id, at)
	if err != nil {
		return writeErr("снятие исполнителя", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("снятие исполнителя: назначение %d уже недействительно", id)
	}
	return nil
}

func (s *Store) MarkStarted(ctx context.Context, q Querier, id int, at time.Time) error {
	tag, err := q.Exec(ctx, `
		UPDATE task_assignments
		SET status = $2, started_at = $3
		WHERE id = $1 AND is_active AND status = $4`,
		id, models.AssignmentInProgress, at, models.AssignmentNotStarted)
	if err != nil {
		return writeErr("начало работы", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrStateRejected
	}
	return nil
}

func (s *Store) MarkCompleted(ctx context.Context, q Querier, id int, at time.Time, comment *string) error {
	tag, err := q.Exec(ctx, `
		UPDATE task_assignments
		SET status = $2, completed_at = $3, comment = $4
		WHERE id = $1 AND is_active AND status = $5`,
		id, models.AssignmentCompleted, at, comment, models.AssignmentInProgress)
	if err != nil {
		return writeErr("завершение работы", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrStateRejected
	}
	return nil
}

func (s *Store) AddHistory(ctx context.Context, q Querier, event models.HistoryWrite) error {
	_, err := q.Exec(ctx, `
		INSERT INTO task_history (task_id, assignment_id, event_type, old_value, new_value, author_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		event.TaskID, event.AssignmentID, event.EventType, event.OldValue, event.NewValue, event.AuthorID, event.At)
	if err != nil {
		return writeErr("запись истории", err)
	}
	return nil
}

func (s *Store) ListTasks(ctx context.Context, filter TaskListFilter) ([]models.TaskListRow, int, error) {
	where, args := taskWhere(filter)
	whereSQL := ""
	if len(where) > 0 {
		whereSQL = " WHERE " + strings.Join(where, " AND ")
	}
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM tasks t`+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("подсчёт задач: %w", err)
	}

	myPos := len(args) + 1
	limitPos := len(args) + 2
	offsetPos := len(args) + 3
	selectArgs := make([]any, 0, len(args)+3)
	selectArgs = append(selectArgs, args...)
	selectArgs = append(selectArgs, filter.ViewerID, filter.Limit, filter.Offset)
	query := fmt.Sprintf(`
		SELECT t.id, t.title, p.id, p.name, wt.id, wt.name,
		       t.planned_start_date, t.planned_end_date, t.status,
		       (SELECT COUNT(*) FROM task_assignments a WHERE a.task_id = t.id AND a.is_active),
		       (SELECT COUNT(*) FROM task_assignments a WHERE a.task_id = t.id AND a.is_active AND a.status = 'completed'),
		       (SELECT a.status FROM task_assignments a
		         WHERE a.task_id = t.id AND a.employee_id = $%d AND a.is_active
		         LIMIT 1)
		FROM tasks t
		JOIN plots p ON p.id = t.plot_id
		JOIN work_types wt ON wt.id = t.work_type_id
		%s
		ORDER BY %s
		LIMIT $%d OFFSET $%d`, myPos, whereSQL, orderBy(filter.Sort, filter.Desc), limitPos, offsetPos)

	rows, err := s.pool.Query(ctx, query, selectArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("список задач: %w", err)
	}
	defer rows.Close()

	items := []models.TaskListRow{}
	for rows.Next() {
		var item models.TaskListRow
		if err := rows.Scan(
			&item.ID, &item.Title, &item.PlotID, &item.PlotName, &item.WorkTypeID, &item.WorkTypeName,
			&item.PlannedStart, &item.PlannedEnd, &item.Status,
			&item.Total, &item.Completed, &item.MyStatus,
		); err != nil {
			return nil, 0, fmt.Errorf("чтение задачи списка: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("список задач: %w", err)
	}
	return items, total, nil
}

func (s *Store) Summary(ctx context.Context, today string, start, end time.Time) (models.StatusCounts, int, int, error) {
	var counts models.StatusCounts
	rows, err := s.pool.Query(ctx, `SELECT status, COUNT(*) FROM tasks GROUP BY status`)
	if err != nil {
		return counts, 0, 0, fmt.Errorf("сводка по статусам: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var status string
		var n int
		if err := rows.Scan(&status, &n); err != nil {
			return counts, 0, 0, fmt.Errorf("чтение сводки: %w", err)
		}
		switch status {
		case models.TaskNotStarted:
			counts.NotStarted = n
		case models.TaskInProgress:
			counts.InProgress = n
		case models.TaskPendingApproval:
			counts.PendingApproval = n
		case models.TaskDone:
			counts.Done = n
		case models.TaskCancelled:
			counts.Cancelled = n
		}
	}
	if err := rows.Err(); err != nil {
		return counts, 0, 0, fmt.Errorf("сводка по статусам: %w", err)
	}

	var overdue int
	if err := s.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM tasks
		WHERE planned_end_date < $1::date
		  AND status NOT IN ('done', 'cancelled')`, today).Scan(&overdue); err != nil {
		return counts, 0, 0, fmt.Errorf("подсчёт просроченных: %w", err)
	}
	var approved int
	if err := s.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM tasks
		WHERE approved_at >= $1 AND approved_at < $2`, start, end).Scan(&approved); err != nil {
		return counts, 0, 0, fmt.Errorf("подсчёт подтверждённых: %w", err)
	}
	return counts, overdue, approved, nil
}

func taskWhere(filter TaskListFilter) ([]string, []any) {
	var where []string
	var args []any
	add := func(cond string, value any) {
		args = append(args, value)
		where = append(where, fmt.Sprintf(cond, len(args)))
	}
	if filter.WorkerOnly {
		add(`EXISTS (
			SELECT 1 FROM task_assignments a
			WHERE a.task_id = t.id AND a.employee_id = $%d AND a.is_active
		)`, filter.ViewerID)
	}
	if filter.Status != "" {
		add("t.status = $%d", filter.Status)
	}
	if filter.HasEmployee {
		add(`EXISTS (
			SELECT 1 FROM task_assignments a
			WHERE a.task_id = t.id AND a.employee_id = $%d AND a.is_active
		)`, filter.EmployeeID)
	}
	if filter.HasWorkType {
		add("t.work_type_id = $%d", filter.WorkTypeID)
	}
	if filter.HasPlot {
		add("t.plot_id = $%d", filter.PlotID)
	}
	if filter.Overdue != nil {
		args = append(args, models.FormatDate(filter.Today))
		clause := fmt.Sprintf("t.planned_end_date < $%d::date AND t.status NOT IN ('done', 'cancelled')", len(args))
		if !*filter.Overdue {
			clause = "NOT (" + clause + ")"
		}
		where = append(where, clause)
	}
	if filter.MyStatus != "" {
		args = append(args, filter.ViewerID, filter.MyStatus)
		where = append(where, fmt.Sprintf(`EXISTS (
			SELECT 1 FROM task_assignments a
			WHERE a.task_id = t.id AND a.employee_id = $%d AND a.is_active AND a.status = $%d
		)`, len(args)-1, len(args)))
	}
	if filter.PlannedEndFrom != nil {
		add("t.planned_end_date >= $%d::date", models.FormatDate(*filter.PlannedEndFrom))
	}
	if filter.PlannedEndTo != nil {
		add("t.planned_end_date <= $%d::date", models.FormatDate(*filter.PlannedEndTo))
	}
	return where, args
}

func orderBy(sort string, desc bool) string {
	var expr string
	switch sort {
	case "created_at":
		expr = "t.created_at"
	case "status":
		expr = "CASE t.status WHEN 'not_started' THEN 1 WHEN 'in_progress' THEN 2 WHEN 'pending_approval' THEN 3 WHEN 'done' THEN 4 WHEN 'cancelled' THEN 5 ELSE 6 END"
	default:
		expr = "t.planned_end_date"
	}
	dir := "ASC"
	if desc {
		dir = "DESC"
	}
	return expr + " " + dir + ", t.id " + dir
}

func scanLocked(row pgx.Row) (models.TaskRecord, error) {
	var rec models.TaskRecord
	err := row.Scan(
		&rec.ID, &rec.Title, &rec.Description, &rec.PlotID, &rec.WorkTypeID,
		&rec.PlannedStart, &rec.PlannedEnd, &rec.Status, &rec.Version,
		&rec.CreatedBy, &rec.CreatedAt, &rec.UpdatedAt,
		&rec.ApprovedAt, &rec.ApprovedBy, &rec.CancelledAt, &rec.CancelledBy, &rec.CancelReason,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.TaskRecord{}, ErrNotFound
	}
	if err != nil {
		return models.TaskRecord{}, fmt.Errorf("чтение задачи: %w", err)
	}
	return rec, nil
}

func scanDetail(row pgx.Row) (models.TaskRecord, error) {
	var rec models.TaskRecord
	err := row.Scan(
		&rec.ID, &rec.Title, &rec.Description,
		&rec.PlotID, &rec.PlotName, &rec.WorkTypeID, &rec.WorkTypeName,
		&rec.PlannedStart, &rec.PlannedEnd, &rec.Status, &rec.Version,
		&rec.CreatedBy, &rec.CreatedByName, &rec.CreatedAt, &rec.UpdatedAt,
		&rec.ApprovedAt, &rec.ApprovedBy, &rec.ApprovedByName,
		&rec.CancelledAt, &rec.CancelledBy, &rec.CancelledByName, &rec.CancelReason,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.TaskRecord{}, ErrNotFound
	}
	if err != nil {
		return models.TaskRecord{}, fmt.Errorf("чтение карточки задачи: %w", err)
	}
	return rec, nil
}

func writeErr(action string, err error) error {
	if err == nil {
		return nil
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		switch pg.Code {
		case "23505":
			return ErrAssigneeTaken
		case "23503":
			return ErrBadReference
		}
	}
	return fmt.Errorf("%s: %w", action, err)
}
