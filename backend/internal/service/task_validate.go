package service

import (
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/models"
	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/repository"
)

type normalizedTask struct {
	Title       string
	Description string
	PlotID      int
	WorkTypeID  int
	Start       time.Time
	End         time.Time
	AssigneeIDs []int
	Version     int
}

func normalizeTask(in models.TaskInput, requireVersion bool) (normalizedTask, error) {
	fields := map[string]string{}
	title := strings.TrimSpace(in.Title)
	description := strings.TrimSpace(in.Description)
	if n := utf8.RuneCountInString(title); n < 3 || n > 150 {
		fields["title"] = "Название должно содержать от 3 до 150 символов"
	}
	if utf8.RuneCountInString(description) > 2000 {
		fields["description"] = "Описание не должно превышать 2000 символов"
	}
	if in.PlotID <= 0 {
		fields["plot_id"] = "Укажите участок"
	}
	if in.WorkTypeID <= 0 {
		fields["work_type_id"] = "Укажите тип работы"
	}
	start, okStart := parseCivil(in.PlannedStart)
	end, okEnd := parseCivil(in.PlannedEnd)
	if !okStart {
		fields["planned_start_date"] = "Укажите дату в формате ГГГГ-ММ-ДД"
	}
	if !okEnd {
		fields["planned_end_date"] = "Укажите дату в формате ГГГГ-ММ-ДД"
	}
	if okStart && okEnd && end.Before(start) {
		fields["planned_end_date"] = "Дата окончания не может быть раньше даты начала"
	}
	if requireVersion && (!in.HasVersion || in.Version < 1) {
		fields["version"] = "Укажите версию задачи"
	}
	emptyAssignees := len(in.AssigneeIDs) == 0
	if !emptyAssignees && duplicateIDs(in.AssigneeIDs) {
		fields["assignee_ids"] = "Список исполнителей содержит дубликаты"
	}
	if len(fields) > 0 {
		return normalizedTask{}, models.Validation(fields)
	}
	if emptyAssignees {
		return normalizedTask{}, models.AssigneesRequired()
	}
	return normalizedTask{
		Title:       title,
		Description: description,
		PlotID:      in.PlotID,
		WorkTypeID:  in.WorkTypeID,
		Start:       start,
		End:         end,
		AssigneeIDs: append([]int(nil), in.AssigneeIDs...),
		Version:     in.Version,
	}, nil
}

func duplicateIDs(ids []int) bool {
	seen := make(map[int]struct{}, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			return true
		}
		seen[id] = struct{}{}
	}
	return false
}

func parseCivil(raw string) (time.Time, bool) {
	raw = trim(raw)
	if len(raw) != 10 {
		return time.Time{}, false
	}
	parsed, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return time.Time{}, false
	}
	return parsed, true
}

func trim(raw string) string {
	return strings.TrimSpace(raw)
}

func validateOptional(raw *string, max int, field, message string) (*string, error) {
	if raw == nil {
		return nil, nil
	}
	value := strings.TrimSpace(*raw)
	if utf8.RuneCountInString(value) > max {
		return nil, models.Validation(map[string]string{field: message})
	}
	if value == "" {
		return nil, nil
	}
	return &value, nil
}

func parseList(role string, params models.TaskListParams) (repository.TaskListFilter, error) {
	filter := repository.TaskListFilter{
		Sort:       "planned_end_date",
		Page:       1,
		Limit:      20,
		WorkerOnly: role == models.RoleWorker,
	}
	fields := map[string]string{}
	if raw := trim(params.Page); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			fields["page"] = "Номер страницы должен быть положительным числом"
		} else {
			filter.Page = n
		}
	}
	if raw := trim(params.PageSize); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 100 {
			fields["page_size"] = "Размер страницы должен быть от 1 до 100"
		} else {
			filter.Limit = n
		}
	}
	if raw := trim(params.Sort); raw != "" {
		switch raw {
		case "planned_end_date", "created_at", "status":
			filter.Sort = raw
		default:
			fields["sort"] = "Сортировка доступна по planned_end_date, created_at или status"
		}
	}
	if raw := trim(params.Order); raw != "" {
		switch strings.ToLower(raw) {
		case "asc":
			filter.Desc = false
		case "desc":
			filter.Desc = true
		default:
			fields["order"] = "Порядок сортировки должен быть asc или desc"
		}
	}
	if role == models.RoleManager {
		parseManagerFilters(&filter, params, fields)
	}
	if role == models.RoleWorker {
		parseWorkerFilters(&filter, params, fields)
	}
	if len(fields) > 0 {
		return repository.TaskListFilter{}, models.Validation(fields)
	}
	filter.Offset = (filter.Page - 1) * filter.Limit
	return filter, nil
}

func parseManagerFilters(filter *repository.TaskListFilter, params models.TaskListParams, fields map[string]string) {
	if raw := trim(params.Status); raw != "" {
		switch raw {
		case models.TaskNotStarted, models.TaskInProgress, models.TaskPendingApproval, models.TaskDone, models.TaskCancelled:
			filter.Status = raw
		default:
			fields["status"] = "Недопустимый статус"
		}
	}
	if raw := trim(params.EmployeeID); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 {
			fields["employee_id"] = "Некорректный исполнитель"
		} else {
			filter.EmployeeID = n
			filter.HasEmployee = true
		}
	}
	if raw := trim(params.WorkTypeID); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 {
			fields["work_type_id"] = "Некорректный тип работы"
		} else {
			filter.WorkTypeID = n
			filter.HasWorkType = true
		}
	}
	if raw := trim(params.PlotID); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 {
			fields["plot_id"] = "Некорректный участок"
		} else {
			filter.PlotID = n
			filter.HasPlot = true
		}
	}
	if raw := trim(params.IsOverdue); raw != "" {
		switch strings.ToLower(raw) {
		case "true":
			value := true
			filter.Overdue = &value
		case "false":
			value := false
			filter.Overdue = &value
		default:
			fields["is_overdue"] = "Признак просрочки должен быть true или false"
		}
	}
}

func parseWorkerFilters(filter *repository.TaskListFilter, params models.TaskListParams, fields map[string]string) {
	if raw := trim(params.MyStatus); raw != "" {
		switch raw {
		case models.AssignmentNotStarted, models.AssignmentInProgress, models.AssignmentCompleted:
			filter.MyStatus = raw
		default:
			fields["my_status"] = "Недопустимый статус"
		}
	}
	var from, to time.Time
	okFrom, okTo := false, false
	if raw := trim(params.PlannedEndFrom); raw != "" {
		parsed, ok := parseCivil(raw)
		if !ok {
			fields["planned_end_from"] = "Укажите дату в формате ГГГГ-ММ-ДД"
		} else {
			from = parsed
			okFrom = true
			filter.PlannedEndFrom = &from
		}
	}
	if raw := trim(params.PlannedEndTo); raw != "" {
		parsed, ok := parseCivil(raw)
		if !ok {
			fields["planned_end_to"] = "Укажите дату в формате ГГГГ-ММ-ДД"
		} else {
			to = parsed
			okTo = true
			filter.PlannedEndTo = &to
		}
	}
	if okFrom && okTo && from.After(to) {
		fields["planned_end_to"] = "Дата «по» не может быть раньше даты «с»"
	}
}
