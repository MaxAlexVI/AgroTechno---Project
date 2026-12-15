package service

import (
	"errors"
	"strings"
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/models"
)

func TestRecalculateStatusExamples(t *testing.T) {
	completed := models.AssignmentCompleted
	inProgress := models.AssignmentInProgress
	notStarted := models.AssignmentNotStarted
	cases := []struct {
		name     string
		statuses []string
		want     string
	}{
		{"1 добавить C к двум завершившим", []string{completed, completed, notStarted}, models.TaskInProgress},
		{"2 снять не начавшего", []string{completed}, models.TaskPendingApproval},
		{"3 снять работающего", []string{completed}, models.TaskPendingApproval},
		{"4 снять единственного работающего", []string{notStarted}, models.TaskNotStarted},
		{"5 второй завершает", []string{completed, completed}, models.TaskPendingApproval},
		{"6 первый начинает", []string{inProgress, notStarted}, models.TaskInProgress},
		{"7 заменить работающего на нового", []string{completed, notStarted}, models.TaskInProgress},
		{"8 снять одного из завершивших", []string{completed}, models.TaskPendingApproval},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := RecalculateStatus(tc.statuses); got != tc.want {
				t.Fatalf("got %s want %s", got, tc.want)
			}
		})
	}
}

func TestAssigneePlanExamples(t *testing.T) {
	completed := models.AssignmentCompleted
	inProgress := models.AssignmentInProgress
	notStarted := models.AssignmentNotStarted
	active := func(id, employee int, status string) models.AssignmentState {
		return models.AssignmentState{ID: id, EmployeeID: employee, Status: status, IsActive: true}
	}
	cases := []struct {
		name      string
		existing  []models.AssignmentState
		requested []int
		want      string
	}{
		{
			name:      "1 добавить C",
			existing:  []models.AssignmentState{active(1, 10, completed), active(2, 11, completed)},
			requested: []int{10, 11, 12},
			want:      models.TaskInProgress,
		},
		{
			name:      "2 снять не начавшего",
			existing:  []models.AssignmentState{active(1, 10, completed), active(2, 11, notStarted)},
			requested: []int{10},
			want:      models.TaskPendingApproval,
		},
		{
			name:      "3 снять работающего",
			existing:  []models.AssignmentState{active(1, 10, completed), active(2, 11, inProgress)},
			requested: []int{10},
			want:      models.TaskPendingApproval,
		},
		{
			name:      "4 снять работающего",
			existing:  []models.AssignmentState{active(1, 10, inProgress), active(2, 11, notStarted)},
			requested: []int{11},
			want:      models.TaskNotStarted,
		},
		{
			name:      "7 заменить B на C",
			existing:  []models.AssignmentState{active(1, 10, completed), active(2, 11, inProgress)},
			requested: []int{10, 12},
			want:      models.TaskInProgress,
		},
		{
			name:      "8 снять одного завершившего",
			existing:  []models.AssignmentState{active(1, 10, completed), active(2, 11, completed)},
			requested: []int{10},
			want:      models.TaskPendingApproval,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			plan, err := PlanAssignees(tc.existing, tc.requested)
			if err != nil {
				t.Fatal(err)
			}
			if got := RecalculateStatus(StatusesAfterPlan(tc.existing, plan)); got != tc.want {
				t.Fatalf("got %s want %s", got, tc.want)
			}
		})
	}

	_, err := PlanAssignees([]models.AssignmentState{
		{ID: 1, EmployeeID: 10, Status: completed, IsActive: false},
	}, []int{10})
	var app *models.AppError
	if !errors.As(err, &app) || app.Code != models.CodeAssigneePreviouslyRemoved {
		t.Fatalf("got %v", err)
	}
}

func TestIsOverdueBoundary(t *testing.T) {
	loc := mustMoscow(t)
	// Срок 2026-12-15 истекает в 00:00 следующего дня по Europe/Moscow (21:00 UTC).
	end := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	before := time.Date(2026, 12, 15, 20, 59, 59, 0, time.UTC)
	atMidnight := time.Date(2026, 12, 15, 21, 0, 0, 0, time.UTC)
	sameDay := TodayIn(before, loc)
	nextDay := TodayIn(atMidnight, loc)
	if !sameDay.Equal(time.Date(2026, 12, 15, 0, 0, 0, 0, loc)) || !nextDay.Equal(time.Date(2026, 12, 16, 0, 0, 0, 0, loc)) {
		t.Fatalf("границы дня %s %s", sameDay, nextDay)
	}

	open := []string{models.TaskNotStarted, models.TaskInProgress, models.TaskPendingApproval}
	for _, status := range open {
		if IsOverdue(status, end, sameDay) {
			t.Fatalf("%s просрочена в день срока", status)
		}
		if !IsOverdue(status, end, nextDay) {
			t.Fatalf("%s не просрочена с 00:00 следующего дня", status)
		}
	}
	for _, status := range []string{models.TaskDone, models.TaskCancelled} {
		if IsOverdue(status, end, sameDay) || IsOverdue(status, end, nextDay) {
			t.Fatalf("%s не должна быть просроченной", status)
		}
	}
}

func TestKindProgressAndActualTimes(t *testing.T) {
	if KindOf(1) != models.KindIndividual || KindOf(2) != models.KindGroup || KindOf(3) != models.KindGroup {
		t.Fatal("kind")
	}
	early := time.Date(2026, 12, 15, 6, 0, 0, 0, time.UTC)
	late := early.Add(2 * time.Hour)
	inactiveStart := early.Add(-time.Hour)
	rows := []models.AssignmentRecord{
		{IsActive: false, Status: models.AssignmentCompleted, StartedAt: &inactiveStart, CompletedAt: &late},
		{IsActive: true, Status: models.AssignmentCompleted, StartedAt: &early, CompletedAt: &early},
		{IsActive: true, Status: models.AssignmentInProgress, StartedAt: &late},
	}
	progress := ProgressOf(rows)
	if progress.Completed != 1 || progress.Total != 2 {
		t.Fatalf("%+v", progress)
	}
	start, end := ActualTimes(models.TaskInProgress, rows)
	if start == nil || !start.Equal(early) || end != nil {
		t.Fatalf("start %v end %v", start, end)
	}
	_, end = ActualTimes(models.TaskPendingApproval, rows)
	if end == nil || !end.Equal(early) {
		t.Fatalf("pending end %v", end)
	}
	_, end = ActualTimes(models.TaskDone, rows)
	if end == nil || !end.Equal(early) {
		t.Fatalf("done end %v", end)
	}
	_, end = ActualTimes(models.TaskCancelled, rows)
	if end != nil {
		t.Fatal("cancelled actual end")
	}
	later := late.Add(time.Hour)
	closed := []models.AssignmentRecord{
		{IsActive: false, Status: models.AssignmentCompleted, StartedAt: &inactiveStart, CompletedAt: &later},
		{IsActive: true, Status: models.AssignmentCompleted, StartedAt: &late, CompletedAt: &early},
		{IsActive: true, Status: models.AssignmentCompleted, StartedAt: &early, CompletedAt: &late},
	}
	start, end = ActualTimes(models.TaskDone, closed)
	if start == nil || !start.Equal(early) || end == nil || !end.Equal(late) {
		t.Fatalf("min start / max end %v %v", start, end)
	}
	_, end = ActualTimes(models.TaskPendingApproval, closed)
	if end == nil || !end.Equal(late) {
		t.Fatalf("pending max end %v", end)
	}
	none := []models.AssignmentRecord{{IsActive: true, Status: models.AssignmentNotStarted}}
	start, end = ActualTimes(models.TaskNotStarted, none)
	if start != nil || end != nil {
		t.Fatal("ещё никто не начал")
	}
}

func TestSummaryBounds(t *testing.T) {
	loc := mustMoscow(t)
	today := time.Date(2026, 12, 15, 0, 0, 0, 0, loc)
	from, to, start, end, err := SummaryBounds("", "", today, loc)
	if err != nil {
		t.Fatal(err)
	}
	if from != "2026-11-16" || to != "2026-12-15" {
		t.Fatalf("default %s %s", from, to)
	}
	if !start.Equal(time.Date(2026, 11, 16, 0, 0, 0, 0, loc)) || !end.Equal(time.Date(2026, 12, 16, 0, 0, 0, 0, loc)) {
		t.Fatalf("default bounds %s %s", start, end)
	}

	from, to, start, end, err = SummaryBounds(" 2026-12-01 ", "2026-12-14", today, loc)
	if err != nil {
		t.Fatal(err)
	}
	if from != "2026-12-01" || to != "2026-12-14" {
		t.Fatalf("%s %s", from, to)
	}
	if !start.Equal(time.Date(2026, 12, 1, 0, 0, 0, 0, loc)) || !end.Equal(time.Date(2026, 12, 15, 0, 0, 0, 0, loc)) {
		t.Fatalf("period %s %s", start, end)
	}

	if _, _, _, _, err := SummaryBounds("2026-12-02", "2026-12-01", today, loc); !errors.As(err, new(*models.AppError)) || codeOf(err) != models.CodeInvalidPeriod {
		t.Fatal(err)
	}
	if _, _, _, _, err := SummaryBounds("2026-12-01", "", today, loc); codeOf(err) != models.CodeInvalidPeriod {
		t.Fatal(err)
	}
	if _, _, _, _, err := SummaryBounds("15.12.2026", "2026-12-20", today, loc); codeOf(err) != models.CodeInvalidPeriod {
		t.Fatal(err)
	}
	_, _, start, end, err = SummaryBounds("2026-12-15", "2026-12-15", today, loc)
	if err != nil || !end.Equal(start.AddDate(0, 0, 1)) {
		t.Fatal(err, start, end)
	}
}

func TestNormalizeTask(t *testing.T) {
	in := validTaskInput()
	got, err := normalizeTask(in, true)
	if err != nil || got.Title != "Вспашка" || got.Version != 4 {
		t.Fatal(err, got)
	}
	in.Title = "  аб  "
	if codeOf(mustErr(normalizeTask(in, false))) != models.CodeValidationError {
		t.Fatal("short title")
	}
	in = validTaskInput()
	in.Title = strings.Repeat("я", 151)
	if codeOf(mustErr(normalizeTask(in, false))) != models.CodeValidationError {
		t.Fatal("long title")
	}
	in = validTaskInput()
	in.Description = strings.Repeat("я", 2001)
	if codeOf(mustErr(normalizeTask(in, false))) != models.CodeValidationError {
		t.Fatal("description")
	}
	in = validTaskInput()
	in.PlannedEnd = "2026-12-01"
	err = mustErr(normalizeTask(in, false))
	var app *models.AppError
	if !errors.As(err, &app) || app.Fields["planned_end_date"] == "" {
		t.Fatal(err)
	}
	in = validTaskInput()
	in.AssigneeIDs = nil
	if codeOf(mustErr(normalizeTask(in, false))) != models.CodeAssigneesRequired {
		t.Fatal("empty assignees")
	}
	in = validTaskInput()
	in.AssigneeIDs = []int{2, 2}
	err = mustErr(normalizeTask(in, false))
	if !errors.As(err, &app) || app.Fields["assignee_ids"] == "" {
		t.Fatal(err)
	}
	in = validTaskInput()
	in.HasVersion = false
	if codeOf(mustErr(normalizeTask(in, true))) != models.CodeValidationError {
		t.Fatal("version")
	}
}

func TestOptionalTextAndListQuery(t *testing.T) {
	if text, err := validateOptional(nil, 1000, "comment", "msg"); err != nil || text != nil {
		t.Fatal(err, text)
	}
	spaces := "   "
	if text, err := validateOptional(&spaces, 1000, "comment", "msg"); err != nil || text != nil {
		t.Fatal(err, text)
	}
	long := strings.Repeat("я", 1001)
	if codeOf(mustErrOptional(&long)) != models.CodeValidationError {
		t.Fatal("comment")
	}
	reason := strings.Repeat("я", 501)
	if _, err := validateOptional(&reason, 500, "reason", "длинная причина"); codeOf(err) != models.CodeValidationError {
		t.Fatal(err)
	}

	filter, err := parseList(models.RoleManager, models.TaskListParams{})
	if err != nil || filter.Sort != "planned_end_date" || filter.Desc || filter.Page != 1 || filter.Limit != 20 || filter.Offset != 0 || filter.WorkerOnly {
		t.Fatalf("%+v %v", filter, err)
	}
	filter, err = parseList(models.RoleManager, models.TaskListParams{Sort: "status", Order: "DESC", Page: "2", PageSize: "100", IsOverdue: "true"})
	if err != nil || filter.Sort != "status" || !filter.Desc || filter.Offset != 100 || filter.Overdue == nil || !*filter.Overdue {
		t.Fatalf("%+v %v", filter, err)
	}
	if codeOf(mustParse(models.RoleManager, models.TaskListParams{PageSize: "101"})) != models.CodeValidationError {
		t.Fatal("page size")
	}
	if codeOf(mustParse(models.RoleManager, models.TaskListParams{Sort: "title"})) != models.CodeValidationError {
		t.Fatal("sort")
	}
	if codeOf(mustParse(models.RoleManager, models.TaskListParams{IsOverdue: "yes"})) != models.CodeValidationError {
		t.Fatal("overdue")
	}
	worker, err := parseList(models.RoleWorker, models.TaskListParams{Status: "done", MyStatus: "in_progress", PlannedEndFrom: "2026-12-01", PlannedEndTo: "2026-12-20"})
	if err != nil || worker.Status != "" || worker.MyStatus != models.AssignmentInProgress || !worker.WorkerOnly || worker.PlannedEndFrom == nil {
		t.Fatalf("%+v %v", worker, err)
	}
	manager, err := parseList(models.RoleManager, models.TaskListParams{MyStatus: "bad", Status: models.TaskDone})
	if err != nil || manager.MyStatus != "" || manager.Status != models.TaskDone || manager.WorkerOnly {
		t.Fatalf("%+v %v", manager, err)
	}
	if codeOf(mustParse(models.RoleWorker, models.TaskListParams{PlannedEndFrom: "2026-12-20", PlannedEndTo: "2026-12-01"})) != models.CodeValidationError {
		t.Fatal("range")
	}
}

func TestListItemHidesMyStatusForManager(t *testing.T) {
	row := models.TaskListRow{ID: 1, Status: models.TaskNotStarted, Total: 1, MyStatus: strPtr("not_started")}
	today := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	if toListItem(row, today, false).MyStatus != nil {
		t.Fatal("manager list includes my_status")
	}
	if toListItem(row, today, true).MyStatus == nil {
		t.Fatal("worker list misses my_status")
	}
}

func validTaskInput() models.TaskInput {
	return models.TaskInput{
		Title:        " Вспашка ",
		Description:  " Север ",
		PlotID:       1,
		WorkTypeID:   1,
		PlannedStart: "2026-12-15",
		PlannedEnd:   "2026-12-20",
		AssigneeIDs:  []int{2, 3},
		HasVersion:   true,
		Version:      4,
	}
}

func mustMoscow(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func codeOf(err error) string {
	var app *models.AppError
	if errors.As(err, &app) {
		return app.Code
	}
	return ""
}

func mustErr(task normalizedTask, err error) error {
	if err == nil {
		return errors.New("expected error")
	}
	return err
}

func mustErrOptional(raw *string) error {
	_, err := validateOptional(raw, 1000, "comment", "msg")
	if err == nil {
		return errors.New("expected error")
	}
	return err
}

func mustParse(role string, params models.TaskListParams) error {
	_, err := parseList(role, params)
	if err == nil {
		return errors.New("expected error")
	}
	return err
}

func strPtr(s string) *string { return &s }
