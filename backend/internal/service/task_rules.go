package service

import (
	"sort"
	"time"

	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/models"
)

// TodayIn — календарный день «сейчас» в часовом поясе приложения.
func TodayIn(now time.Time, loc *time.Location) time.Time {
	n := now.In(loc)
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, loc)
}

// RecalculateStatus применяет алгоритм 4.2 к действующим назначениям.
// На вход передаётся уже итоговое множество A (после добавления, снятия или смены индивидуального статуса).
func RecalculateStatus(activeStatuses []string) string {
	if len(activeStatuses) == 0 {
		return models.TaskNotStarted
	}
	allCompleted := true
	allNotStarted := true
	for _, status := range activeStatuses {
		if status != models.AssignmentCompleted {
			allCompleted = false
		}
		if status != models.AssignmentNotStarted {
			allNotStarted = false
		}
	}
	if allCompleted {
		return models.TaskPendingApproval
	}
	if allNotStarted {
		return models.TaskNotStarted
	}
	return models.TaskInProgress
}

// IsOverdue — срок истёк с 00:00 следующего дня, кроме done и cancelled.
// plannedEnd и today сравниваются как календарные даты в своих часовых поясах.
func IsOverdue(status string, plannedEnd, today time.Time) bool {
	if status == models.TaskDone || status == models.TaskCancelled {
		return false
	}
	return ymd(plannedEnd) < ymd(today)
}

func ymd(t time.Time) int {
	y, m, d := t.Date()
	return y*10000 + int(m)*100 + d
}

// KindOf — один действующий исполнитель даёт individual, два и больше — group.
func KindOf(activeCount int) string {
	if activeCount >= 2 {
		return models.KindGroup
	}
	return models.KindIndividual
}

// ProgressOf считает завершивших среди действующих назначений.
func ProgressOf(assignments []models.AssignmentRecord) models.Progress {
	var progress models.Progress
	for _, assignment := range assignments {
		if !assignment.IsActive {
			continue
		}
		progress.Total++
		if assignment.Status == models.AssignmentCompleted {
			progress.Completed++
		}
	}
	return progress
}

// ActualTimes считает фактические сроки по правилу 4.6.
// actual_end_at заполняется только для pending_approval и done.
func ActualTimes(taskStatus string, assignments []models.AssignmentRecord) (start, end *time.Time) {
	for _, assignment := range assignments {
		if !assignment.IsActive {
			continue
		}
		if assignment.StartedAt != nil && (start == nil || assignment.StartedAt.Before(*start)) {
			value := *assignment.StartedAt
			start = &value
		}
		if assignment.CompletedAt != nil && (end == nil || assignment.CompletedAt.After(*end)) {
			value := *assignment.CompletedAt
			end = &value
		}
	}
	if taskStatus != models.TaskPendingApproval && taskStatus != models.TaskDone {
		end = nil
	}
	return start, end
}

// AssigneePlan — кого добавить и кого снять относительно действующих назначений.
type AssigneePlan struct {
	Add    []int
	Remove []models.AssignmentState
}

// PlanAssignees сравнивает запрошенный состав с уже существующими назначениями.
// Повторно включить ранее снятого сотрудника нельзя.
func PlanAssignees(existing []models.AssignmentState, requested []int) (AssigneePlan, error) {
	byEmployee := make(map[int]models.AssignmentState, len(existing))
	for _, assignment := range existing {
		byEmployee[assignment.EmployeeID] = assignment
	}
	want := make(map[int]struct{}, len(requested))
	var add []int
	for _, employeeID := range requested {
		if _, seen := want[employeeID]; seen {
			continue
		}
		want[employeeID] = struct{}{}
		previous, ok := byEmployee[employeeID]
		if !ok {
			add = append(add, employeeID)
			continue
		}
		if !previous.IsActive {
			return AssigneePlan{}, models.AssigneePreviouslyRemoved()
		}
	}
	var remove []models.AssignmentState
	for _, assignment := range existing {
		if !assignment.IsActive {
			continue
		}
		if _, ok := want[assignment.EmployeeID]; !ok {
			remove = append(remove, assignment)
		}
	}
	sort.Slice(remove, func(i, j int) bool { return remove[i].ID < remove[j].ID })
	return AssigneePlan{Add: add, Remove: remove}, nil
}

// StatusesAfterPlan — статусы действующих назначений после применения плана.
// Новые исполнители получают not_started.
func StatusesAfterPlan(existing []models.AssignmentState, plan AssigneePlan) []string {
	removed := make(map[int]struct{}, len(plan.Remove))
	for _, assignment := range plan.Remove {
		removed[assignment.EmployeeID] = struct{}{}
	}
	statuses := make([]string, 0, len(existing)+len(plan.Add))
	for _, assignment := range existing {
		if !assignment.IsActive {
			continue
		}
		if _, ok := removed[assignment.EmployeeID]; ok {
			continue
		}
		statuses = append(statuses, assignment.Status)
	}
	for range plan.Add {
		statuses = append(statuses, models.AssignmentNotStarted)
	}
	return statuses
}

// SummaryBounds проверяет период сводки и возвращает полуинтервал [start, end)
// в часовом поясе приложения. Пустые границы — последние 30 дней, включая сегодня.
func SummaryBounds(fromRaw, toRaw string, today time.Time, loc *time.Location) (fromStr, toStr string, start, end time.Time, err error) {
	fromRaw = trim(fromRaw)
	toRaw = trim(toRaw)
	var from, to time.Time
	switch {
	case fromRaw == "" && toRaw == "":
		to = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, loc)
		from = to.AddDate(0, 0, -29)
	case fromRaw == "" || toRaw == "":
		return "", "", time.Time{}, time.Time{}, models.InvalidPeriod()
	default:
		parsedFrom, ok := parseCivil(fromRaw)
		if !ok {
			return "", "", time.Time{}, time.Time{}, models.InvalidPeriod()
		}
		parsedTo, ok := parseCivil(toRaw)
		if !ok {
			return "", "", time.Time{}, time.Time{}, models.InvalidPeriod()
		}
		from = time.Date(parsedFrom.Year(), parsedFrom.Month(), parsedFrom.Day(), 0, 0, 0, 0, loc)
		to = time.Date(parsedTo.Year(), parsedTo.Month(), parsedTo.Day(), 0, 0, 0, 0, loc)
	}
	if from.After(to) {
		return "", "", time.Time{}, time.Time{}, models.InvalidPeriod()
	}
	return models.FormatDate(from), models.FormatDate(to), from, to.AddDate(0, 0, 1), nil
}
