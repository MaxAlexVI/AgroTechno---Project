package models

import (
	"fmt"
	"time"
)

const (
	TaskNotStarted      = "not_started"
	TaskInProgress      = "in_progress"
	TaskPendingApproval = "pending_approval"
	TaskDone            = "done"
	TaskCancelled       = "cancelled"

	AssignmentNotStarted = "not_started"
	AssignmentInProgress = "in_progress"
	AssignmentCompleted  = "completed"

	KindIndividual = "individual"
	KindGroup      = "group"

	EventTaskCreated         = "task_created"
	EventTaskUpdated         = "task_updated"
	EventAssigneeAdded       = "assignee_added"
	EventAssigneeRemoved     = "assignee_removed"
	EventAssignmentStarted   = "assignment_started"
	EventAssignmentCompleted = "assignment_completed"
	EventStatusChanged       = "status_changed"
	EventTaskApproved        = "task_approved"
	EventTaskCancelled       = "task_cancelled"
)

// IsFinalTask — «Подтверждена» и «Отменена» не меняются.
func IsFinalTask(status string) bool {
	return status == TaskDone || status == TaskCancelled
}

// Date — календарная дата в JSON (YYYY-MM-DD).
type Date time.Time

func (d Date) MarshalJSON() ([]byte, error) {
	y, m, day := time.Time(d).Date()
	return fmt.Appendf(nil, `"%04d-%02d-%02d"`, y, int(m), day), nil
}

// Timestamp — метка времени в JSON (RFC3339, UTC).
type Timestamp time.Time

func (t Timestamp) MarshalJSON() ([]byte, error) {
	return []byte(`"` + time.Time(t).UTC().Format(time.RFC3339) + `"`), nil
}

// FormatDate возвращает календарную дату в часовом поясе самого значения.
func FormatDate(t time.Time) string {
	y, m, d := t.Date()
	return fmt.Sprintf("%04d-%02d-%02d", y, int(m), d)
}

// PersonRef — сотрудник в ответах задач и истории.
type PersonRef struct {
	ID       int    `json:"id"`
	FullName string `json:"full_name"`
}

// Progress — сколько действующих исполнителей завершили работу.
type Progress struct {
	Completed int `json:"completed"`
	Total     int `json:"total"`
}

// TaskListItem — элемент GET /api/tasks. MyStatus заполняется только работнику.
type TaskListItem struct {
	ID           int      `json:"id"`
	Title        string   `json:"title"`
	Plot         NamedRef `json:"plot"`
	WorkType     NamedRef `json:"work_type"`
	PlannedStart Date     `json:"planned_start_date"`
	PlannedEnd   Date     `json:"planned_end_date"`
	Status       string   `json:"status"`
	Kind         string   `json:"kind"`
	IsOverdue    bool     `json:"is_overdue"`
	Progress     Progress `json:"progress"`
	MyStatus     *string  `json:"my_status,omitempty"`
}

// TaskList — страница списка задач.
type TaskList struct {
	Items    []TaskListItem `json:"items"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
	Total    int            `json:"total"`
}

// Assignment — назначение в карточке задачи.
type Assignment struct {
	ID          int        `json:"id"`
	Employee    PersonRef  `json:"employee"`
	Status      string     `json:"status"`
	StartedAt   *Timestamp `json:"started_at"`
	CompletedAt *Timestamp `json:"completed_at"`
	Comment     *string    `json:"comment"`
	IsActive    bool       `json:"is_active"`
	RemovedAt   *Timestamp `json:"removed_at"`
}

// HistoryEvent — запись task_history.
type HistoryEvent struct {
	ID           int       `json:"id"`
	EventType    string    `json:"event_type"`
	AssignmentID *int      `json:"assignment_id"`
	OldValue     *string   `json:"old_value"`
	NewValue     *string   `json:"new_value"`
	Author       PersonRef `json:"author"`
	CreatedAt    Timestamp `json:"created_at"`
}

// TaskDetail — карточка GET /api/tasks/{id} и ответ изменяющих операций.
type TaskDetail struct {
	ID           int            `json:"id"`
	Title        string         `json:"title"`
	Description  string         `json:"description"`
	Plot         NamedRef       `json:"plot"`
	WorkType     NamedRef       `json:"work_type"`
	PlannedStart Date           `json:"planned_start_date"`
	PlannedEnd   Date           `json:"planned_end_date"`
	ActualStart  *Timestamp     `json:"actual_start_at"`
	ActualEnd    *Timestamp     `json:"actual_end_at"`
	Status       string         `json:"status"`
	Kind         string         `json:"kind"`
	IsOverdue    bool           `json:"is_overdue"`
	Progress     Progress       `json:"progress"`
	Version      int            `json:"version"`
	CreatedBy    PersonRef      `json:"created_by"`
	ApprovedAt   *Timestamp     `json:"approved_at"`
	ApprovedBy   *PersonRef     `json:"approved_by"`
	CancelledAt  *Timestamp     `json:"cancelled_at"`
	CancelledBy  *PersonRef     `json:"cancelled_by"`
	CancelReason *string        `json:"cancel_reason"`
	Assignments  []Assignment   `json:"assignments"`
	History      []HistoryEvent `json:"history"`
}

// StatusCounts — текущий срез задач по общему статусу.
type StatusCounts struct {
	NotStarted      int `json:"not_started"`
	InProgress      int `json:"in_progress"`
	PendingApproval int `json:"pending_approval"`
	Done            int `json:"done"`
	Cancelled       int `json:"cancelled"`
}

// SummaryPeriod — границы, которые вернул GET /api/summary.
type SummaryPeriod struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Summary — ответ сводки руководителя.
type Summary struct {
	Period           SummaryPeriod `json:"period"`
	ByStatus         StatusCounts  `json:"by_status"`
	Overdue          int           `json:"overdue"`
	ApprovedInPeriod int           `json:"approved_in_period"`
}

// TaskListParams — сырые query-параметры списка. Пустая строка значит «параметр не передан».
type TaskListParams struct {
	Page           string
	PageSize       string
	Sort           string
	Order          string
	Status         string
	EmployeeID     string
	WorkTypeID     string
	PlotID         string
	IsOverdue      string
	MyStatus       string
	PlannedEndFrom string
	PlannedEndTo   string
}

// TaskInput — тело создания и редактирования до проверки правил.
type TaskInput struct {
	Title        string
	Description  string
	PlotID       int
	WorkTypeID   int
	PlannedStart string
	PlannedEnd   string
	AssigneeIDs  []int
	HasVersion   bool
	Version      int
}

// TaskRecord — строка tasks вместе с подписями справочников.
type TaskRecord struct {
	ID              int
	Title           string
	Description     string
	PlotID          int
	PlotName        string
	WorkTypeID      int
	WorkTypeName    string
	PlannedStart    time.Time
	PlannedEnd      time.Time
	Status          string
	Version         int
	CreatedBy       int
	CreatedByName   string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	ApprovedAt      *time.Time
	ApprovedBy      *int
	ApprovedByName  *string
	CancelledAt     *time.Time
	CancelledBy     *int
	CancelledByName *string
	CancelReason    *string
}

// AssignmentRecord — строка назначения для расчётов и карточки.
type AssignmentRecord struct {
	ID           int
	EmployeeID   int
	EmployeeName string
	Status       string
	StartedAt    *time.Time
	CompletedAt  *time.Time
	Comment      *string
	IsActive     bool
	RemovedAt    *time.Time
}

// AssignmentState — поля, по которым считается состав и общий статус.
type AssignmentState struct {
	ID         int
	EmployeeID int
	Status     string
	IsActive   bool
}

// HistoryRecord — строка истории до сборки DTO.
type HistoryRecord struct {
	ID           int
	EventType    string
	AssignmentID *int
	OldValue     *string
	NewValue     *string
	AuthorID     int
	AuthorName   string
	CreatedAt    time.Time
}

// HistoryWrite — вставка события в той же транзакции, что и изменение задачи.
type HistoryWrite struct {
	TaskID       int
	AssignmentID *int
	EventType    string
	OldValue     *string
	NewValue     *string
	AuthorID     int
	At           time.Time
}

// TaskListRow — строка страницы списка до вычисления kind и is_overdue.
type TaskListRow struct {
	ID           int
	Title        string
	PlotID       int
	PlotName     string
	WorkTypeID   int
	WorkTypeName string
	PlannedStart time.Time
	PlannedEnd   time.Time
	Status       string
	Completed    int
	Total        int
	MyStatus     *string
}
