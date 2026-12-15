package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	pgxmigrate "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/db"
	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/handler"
	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/models"
	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/repository"
	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/service"
	"github.com/MaxAlexVI/AgroTechno---Project/backend/migrations"
)

// Интеграционные тесты раздела 11 ТЗ. По умолчанию поднимается PostgreSQL в контейнере.
// TEST_DATABASE_URL, если задан, заменяет контейнер: учётка должна уметь создавать базы.
func TestAPIIntegration(t *testing.T) {
	env := setupIntegration(t)
	t.Run("lifecycle", func(t *testing.T) { env.testLifecycle(t) })
	t.Run("status examples", func(t *testing.T) { env.testStatusExamples(t) })
	t.Run("permissions", func(t *testing.T) { env.testPermissions(t) })
	t.Run("error codes", func(t *testing.T) { env.testErrorCodes(t) })
	t.Run("rollback", func(t *testing.T) { env.testRollback(t) })
	t.Run("overdue", func(t *testing.T) { env.testOverdue(t) })
	t.Run("concurrent approve and assign", func(t *testing.T) { env.testConcurrentApproveAndAssign(t) })
}

type apiEnv struct {
	handler  http.Handler
	pool     *pgxpool.Pool
	loc      *time.Location
	manager  session
	workers  map[string]session
	ids      map[string]int
	plotID   int
	workID   int
	password map[string]string
}

type session struct {
	handler http.Handler
	cookie  string
	csrf    string
	ip      string
	userID  int
}

type taskView struct {
	ID          int              `json:"id"`
	Title       string           `json:"title"`
	Status      string           `json:"status"`
	Kind        string           `json:"kind"`
	IsOverdue   bool             `json:"is_overdue"`
	Progress    models.Progress  `json:"progress"`
	Version     int              `json:"version"`
	ActualStart *string          `json:"actual_start_at"`
	ActualEnd   *string          `json:"actual_end_at"`
	Assignments []assignmentView `json:"assignments"`
}

type assignmentView struct {
	Status   string  `json:"status"`
	IsActive bool    `json:"is_active"`
	Comment  *string `json:"comment"`
	Employee struct {
		ID       int    `json:"id"`
		FullName string `json:"full_name"`
	} `json:"employee"`
}

type listItem struct {
	ID        int             `json:"id"`
	Status    string          `json:"status"`
	Kind      string          `json:"kind"`
	IsOverdue bool            `json:"is_overdue"`
	Progress  models.Progress `json:"progress"`
	MyStatus  *string         `json:"my_status"`
}

type taskSnap struct {
	version int
	history int
	title   string
	status  string
}

func setupIntegration(t *testing.T) *apiEnv {
	t.Helper()
	raw := strings.TrimSpace(os.Getenv("TEST_DATABASE_URL"))
	if raw == "" {
		raw = startPostgresContainer(t)
	}
	ctx := context.Background()
	dsn, drop, err := provisionDatabase(ctx, raw)
	if err != nil {
		t.Fatalf("подготовка тестовой БД: %v", err)
	}
	t.Cleanup(drop)

	pool, err := db.NewPool(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	if !t.Run("migrations", func(t *testing.T) {
		if err := db.Migrate(pool); err != nil {
			t.Fatal(err)
		}
		if got := countAppTables(t, pool); got != 8 {
			t.Fatalf("после up таблиц %d, ожидалось 8", got)
		}
		if err := migrateDown(pool); err != nil {
			t.Fatal(err)
		}
		if got := countAppTables(t, pool); got != 0 {
			t.Fatalf("после down осталось таблиц %d", got)
		}
		if err := db.Migrate(pool); err != nil {
			t.Fatalf("повторный up: %v", err)
		}
		if got := countAppTables(t, pool); got != 8 {
			t.Fatalf("после повторного up таблиц %d", got)
		}
	}) {
		t.FailNow()
	}

	managerPass, err := randomSecret()
	if err != nil {
		t.Fatal(err)
	}
	workerPass, err := randomSecret()
	if err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	if err := db.Seed(ctx, pool, managerPass, workerPass, log); err != nil {
		t.Fatal(err)
	}
	loc, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		t.Fatal(err)
	}
	store := repository.New(pool)
	authSvc, err := service.NewAuthService(store, 12*time.Hour, service.SystemClock{}, log)
	if err != nil {
		t.Fatal(err)
	}
	h := newRouter(
		log,
		authSvc,
		handler.NewHealthHandler(service.NewHealthService(pool), log),
		handler.NewAuthHandler(authSvc, false, log),
		handler.NewReferenceHandler(service.NewReferenceService(store), log),
		handler.NewTaskHandler(service.NewTaskService(store, service.SystemClock{}, loc), log),
	)
	env := &apiEnv{
		handler:  h,
		pool:     pool,
		loc:      loc,
		workers:  map[string]session{},
		ids:      map[string]int{},
		password: map[string]string{"manager": managerPass, "worker": workerPass},
	}
	env.manager = env.login(t, "manager", managerPass, "10.0.0.10")
	for i, login := range []string{"worker1", "worker2", "worker3", "worker4"} {
		env.workers[login] = env.login(t, login, workerPass, fmt.Sprintf("10.0.0.%d", 20+i))
		env.ids[login] = env.workers[login].userID
	}
	env.ids["manager"] = env.manager.userID
	env.loadRefs(t)
	return env
}

func (e *apiEnv) testLifecycle(t *testing.T) {
	w1 := e.ids["worker1"]
	w2 := e.ids["worker2"]
	before := e.summary(t, "")
	today := service.TodayIn(time.Now(), e.loc)
	if before.Period.To != models.FormatDate(today) || before.Period.From != models.FormatDate(today.AddDate(0, 0, -29)) {
		t.Fatalf("период по умолчанию %+v", before.Period)
	}

	task := e.create(t, "Групповая вспашка поля", []int{w1, w2}, "", "")
	if task.Status != models.TaskNotStarted || task.Kind != models.KindGroup || task.Version != 1 {
		t.Fatalf("создание %+v", task)
	}
	if task.Progress.Completed != 0 || task.Progress.Total != 2 || task.IsOverdue || task.ActualStart != nil || task.ActualEnd != nil {
		t.Fatalf("новая задача %+v", task)
	}
	if st, ok := task.activeStatus(w1); !ok || st != models.AssignmentNotStarted {
		t.Fatalf("назначение A %+v", task.Assignments)
	}
	if st, ok := task.activeStatus(w2); !ok || st != models.AssignmentNotStarted {
		t.Fatalf("назначение B %+v", task.Assignments)
	}

	listed := e.findListItem(t, e.manager, task.ID)
	if listed.Kind != models.KindGroup || listed.Status != models.TaskNotStarted || listed.MyStatus != nil || listed.Progress.Total != 2 {
		t.Fatalf("список руководителя %+v", listed)
	}
	if item := e.findListItem(t, e.workers["worker1"], task.ID); item.MyStatus == nil || *item.MyStatus != models.AssignmentNotStarted {
		t.Fatalf("список работника %+v", item)
	}
	created := e.summary(t, "")
	if created.ByStatus.NotStarted != before.ByStatus.NotStarted+1 {
		t.Fatalf("сводка после создания %+v -> %+v", before.ByStatus, created.ByStatus)
	}

	task = e.workers["worker1"].start(t, task.ID)
	if task.Status != models.TaskInProgress || task.Version != 2 || task.ActualStart == nil || task.ActualEnd != nil {
		t.Fatalf("после старта A %+v", task)
	}
	if st, _ := task.activeStatus(w2); st != models.AssignmentNotStarted {
		t.Fatalf("старт A затронул B: %+v", task.Assignments)
	}
	if task.Progress.Completed != 0 || task.Progress.Total != 2 {
		t.Fatalf("прогресс после старта %+v", task.Progress)
	}

	task = e.workers["worker1"].complete(t, task.ID, "Северная часть готова")
	if task.Status != models.TaskInProgress || task.Progress.Completed != 1 || task.Progress.Total != 2 {
		t.Fatalf("прогресс 1/2 %+v", task)
	}
	if st, _ := task.activeStatus(w1); st != models.AssignmentCompleted {
		t.Fatal(task.Assignments)
	}
	if st, _ := task.activeStatus(w2); st != models.AssignmentNotStarted {
		t.Fatal("B изменился вместе с A")
	}
	if comment := task.commentOf(w1); comment == nil || *comment != "Северная часть готова" {
		t.Fatalf("комментарий %v", comment)
	}
	if item := e.findListItem(t, e.workers["worker1"], task.ID); item.MyStatus == nil || *item.MyStatus != models.AssignmentCompleted || item.Progress.Completed != 1 {
		t.Fatalf("мой статус A %+v", item)
	}
	if item := e.findListItem(t, e.workers["worker2"], task.ID); item.MyStatus == nil || *item.MyStatus != models.AssignmentNotStarted {
		t.Fatalf("мой статус B %+v", item)
	}
	filtered := e.list(t, e.workers["worker1"], "/api/tasks?my_status=completed&page_size=100")
	if !listHas(filtered, task.ID) {
		t.Fatal("фильтр my_status не показал завершённое назначение")
	}
	if listHas(e.list(t, e.workers["worker2"], "/api/tasks?my_status=completed&page_size=100"), task.ID) {
		t.Fatal("фильтр my_status показал чужое завершение")
	}

	task = e.workers["worker2"].start(t, task.ID)
	if st, _ := task.activeStatus(w1); st != models.AssignmentCompleted {
		t.Fatal("старт B сбросил A")
	}
	task = e.workers["worker2"].complete(t, task.ID, "Южная часть готова")
	if task.Status != models.TaskPendingApproval || task.Progress.Completed != 2 || task.Progress.Total != 2 || task.ActualEnd == nil {
		t.Fatalf("ожидание подтверждения %+v", task)
	}
	pendingList := e.list(t, e.manager, "/api/tasks?status=pending_approval&page_size=100")
	if !listHas(pendingList, task.ID) {
		t.Fatal("задача не попала в фильтр ожидания подтверждения")
	}
	pendingSummary := e.summary(t, "")
	if pendingSummary.ByStatus.PendingApproval != created.ByStatus.PendingApproval+1 || pendingSummary.ByStatus.NotStarted != before.ByStatus.NotStarted {
		t.Fatalf("сводка в ожидании %+v", pendingSummary.ByStatus)
	}

	rec := e.manager.do(t, http.MethodPost, fmt.Sprintf("/api/tasks/%d/approve", task.ID), "", true)
	if rec.Code != http.StatusOK {
		t.Fatalf("approve %d %s", rec.Code, rec.Body.String())
	}
	task = decodeTask(t, rec)
	if task.Status != models.TaskDone || task.IsOverdue || task.ActualEnd == nil {
		t.Fatalf("подтверждение %+v", task)
	}
	done := e.summary(t, "")
	if done.ByStatus.Done != pendingSummary.ByStatus.Done+1 || done.ApprovedInPeriod != pendingSummary.ApprovedInPeriod+1 {
		t.Fatalf("сводка после подтверждения %+v approved %d -> %d", done.ByStatus, pendingSummary.ApprovedInPeriod, done.ApprovedInPeriod)
	}
	if done.ByStatus.PendingApproval != pendingSummary.ByStatus.PendingApproval-1 {
		t.Fatalf("ожидание не уменьшилось %+v", done.ByStatus)
	}
	if listHas(e.list(t, e.manager, "/api/tasks?status=pending_approval&page_size=100"), task.ID) {
		t.Fatal("подтверждённая задача осталась в фильтре ожидания")
	}
	if !listHas(e.list(t, e.manager, "/api/tasks?status=done&page_size=100"), task.ID) {
		t.Fatal("подтверждённая задача не видна в фильтре")
	}
}

func (e *apiEnv) testStatusExamples(t *testing.T) {
	w1 := e.ids["worker1"]
	w2 := e.ids["worker2"]
	w3 := e.ids["worker3"]

	t.Run("1 add C", func(t *testing.T) {
		task := e.finishWorkers(t, "Пример 1", w1, w2)
		if task.Status != models.TaskPendingApproval {
			t.Fatal(task.Status)
		}
		task = e.update(t, task, "Пример 1", []int{w1, w2, w3})
		if task.Status != models.TaskInProgress || task.Progress.Completed != 2 || task.Progress.Total != 3 {
			t.Fatalf("%s %+v", task.Status, task.Progress)
		}
		if st, ok := task.activeStatus(w3); !ok || st != models.AssignmentNotStarted {
			t.Fatal(task.Assignments)
		}
	})

	t.Run("2 remove not started", func(t *testing.T) {
		task := e.create(t, "Пример 2", []int{w1, w2}, "", "")
		task = e.workers["worker1"].start(t, task.ID)
		task = e.workers["worker1"].complete(t, task.ID, "A")
		task = e.update(t, task, "Пример 2", []int{w1})
		if task.Status != models.TaskPendingApproval || task.Progress.Total != 1 {
			t.Fatalf("%s %+v", task.Status, task.Progress)
		}
	})

	t.Run("3 remove in progress", func(t *testing.T) {
		task := e.create(t, "Пример 3", []int{w1, w2}, "", "")
		task = e.workers["worker1"].start(t, task.ID)
		task = e.workers["worker1"].complete(t, task.ID, "A")
		task = e.workers["worker2"].start(t, task.ID)
		task = e.update(t, task, "Пример 3", []int{w1})
		if task.Status != models.TaskPendingApproval {
			t.Fatal(task.Status)
		}
	})

	t.Run("4 remove the only started", func(t *testing.T) {
		task := e.create(t, "Пример 4", []int{w1, w2}, "", "")
		task = e.workers["worker1"].start(t, task.ID)
		task = e.update(t, task, "Пример 4", []int{w2})
		if task.Status != models.TaskNotStarted {
			t.Fatal(task.Status)
		}
		if st, ok := task.activeStatus(w2); !ok || st != models.AssignmentNotStarted {
			t.Fatal(task.Assignments)
		}
	})

	t.Run("5 second completes", func(t *testing.T) {
		task := e.create(t, "Пример 5", []int{w1, w2}, "", "")
		task = e.workers["worker1"].start(t, task.ID)
		task = e.workers["worker1"].complete(t, task.ID, "A")
		task = e.workers["worker2"].start(t, task.ID)
		if task.Status != models.TaskInProgress {
			t.Fatal(task.Status)
		}
		task = e.workers["worker2"].complete(t, task.ID, "B")
		if task.Status != models.TaskPendingApproval || task.Progress.Completed != 2 {
			t.Fatalf("%s %+v", task.Status, task.Progress)
		}
	})

	t.Run("6 first starts", func(t *testing.T) {
		task := e.create(t, "Пример 6", []int{w1, w2}, "", "")
		task = e.workers["worker1"].start(t, task.ID)
		if task.Status != models.TaskInProgress {
			t.Fatal(task.Status)
		}
		if st, _ := task.activeStatus(w2); st != models.AssignmentNotStarted {
			t.Fatal(task.Assignments)
		}
	})

	t.Run("7 replace B with C", func(t *testing.T) {
		task := e.create(t, "Пример 7", []int{w1, w2}, "", "")
		task = e.workers["worker1"].start(t, task.ID)
		task = e.workers["worker1"].complete(t, task.ID, "A")
		task = e.workers["worker2"].start(t, task.ID)
		task = e.update(t, task, "Пример 7", []int{w1, w3})
		if task.Status != models.TaskInProgress {
			t.Fatal(task.Status)
		}
		if st, ok := task.activeStatus(w3); !ok || st != models.AssignmentNotStarted {
			t.Fatal(task.Assignments)
		}
		if _, ok := task.activeStatus(w2); ok {
			t.Fatal("B остался действующим")
		}
	})

	t.Run("8 remove one completed", func(t *testing.T) {
		task := e.finishWorkers(t, "Пример 8", w1, w2)
		task = e.update(t, task, "Пример 8", []int{w1})
		if task.Status != models.TaskPendingApproval || task.Kind != models.KindIndividual || task.Progress.Completed != 1 || task.Progress.Total != 1 {
			t.Fatalf("%s %s %+v", task.Status, task.Kind, task.Progress)
		}
	})
}

func (e *apiEnv) testPermissions(t *testing.T) {
	w1 := e.ids["worker1"]
	w2 := e.ids["worker2"]
	anon := session{handler: e.handler, ip: "10.0.0.50"}
	task := e.create(t, "Чужая задача", []int{w1}, "", "")

	checks := []struct {
		name   string
		as     session
		method string
		path   string
		body   string
		csrf   bool
		status int
		code   string
	}{
		{"health anon", anon, http.MethodGet, "/api/health", "", false, http.StatusOK, ""},
		{"health manager", e.manager, http.MethodGet, "/api/health", "", false, http.StatusOK, ""},
		{"me anon", anon, http.MethodGet, "/api/auth/me", "", false, http.StatusUnauthorized, models.CodeUnauthorized},
		{"me worker", e.workers["worker1"], http.MethodGet, "/api/auth/me", "", false, http.StatusOK, ""},
		{"references anon", anon, http.MethodGet, "/api/references", "", false, http.StatusUnauthorized, models.CodeUnauthorized},
		{"tasks anon", anon, http.MethodGet, "/api/tasks", "", false, http.StatusUnauthorized, models.CodeUnauthorized},
		{"task anon", anon, http.MethodGet, fmt.Sprintf("/api/tasks/%d", task.ID), "", false, http.StatusUnauthorized, models.CodeUnauthorized},
		{"summary anon", anon, http.MethodGet, "/api/summary", "", false, http.StatusUnauthorized, models.CodeUnauthorized},
		{"create anon", anon, http.MethodPost, "/api/tasks", e.payload("Новая задача", []int{w1}, nil, "", ""), true, http.StatusUnauthorized, models.CodeUnauthorized},
		{"summary worker", e.workers["worker1"], http.MethodGet, "/api/summary", "", false, http.StatusForbidden, models.CodeForbidden},
		{"create worker", e.workers["worker1"], http.MethodPost, "/api/tasks", e.payload("Новая задача", []int{w1}, nil, "", ""), true, http.StatusForbidden, models.CodeForbidden},
		{"approve worker missing", e.workers["worker1"], http.MethodPost, "/api/tasks/999999/approve", "", true, http.StatusForbidden, models.CodeForbidden},
		{"cancel worker", e.workers["worker1"], http.MethodPost, fmt.Sprintf("/api/tasks/%d/cancel", task.ID), "", true, http.StatusForbidden, models.CodeForbidden},
		{"put worker", e.workers["worker1"], http.MethodPut, fmt.Sprintf("/api/tasks/%d", task.ID), e.payload(task.Title, []int{w1}, &task.Version, "", ""), true, http.StatusForbidden, models.CodeForbidden},
		{"start manager", e.manager, http.MethodPost, fmt.Sprintf("/api/tasks/%d/assignments/start", task.ID), "", true, http.StatusForbidden, models.CodeForbidden},
		{"complete manager", e.manager, http.MethodPost, fmt.Sprintf("/api/tasks/%d/assignments/complete", task.ID), `{"comment":"нет"}`, true, http.StatusForbidden, models.CodeForbidden},
		{"references manager", e.manager, http.MethodGet, "/api/references", "", false, http.StatusOK, ""},
		{"references worker", e.workers["worker1"], http.MethodGet, "/api/references", "", false, http.StatusOK, ""},
		{"own task worker", e.workers["worker1"], http.MethodGet, fmt.Sprintf("/api/tasks/%d", task.ID), "", false, http.StatusOK, ""},
		{"foreign task", e.workers["worker2"], http.MethodGet, fmt.Sprintf("/api/tasks/%d", task.ID), "", false, http.StatusNotFound, models.CodeNotFound},
		{"missing task", e.manager, http.MethodGet, "/api/tasks/999999", "", false, http.StatusNotFound, models.CodeNotFound},
	}
	for _, tc := range checks {
		t.Run(tc.name, func(t *testing.T) {
			rec := tc.as.do(t, tc.method, tc.path, tc.body, tc.csrf)
			if tc.code == "" {
				if rec.Code != tc.status {
					t.Fatalf("status %d %s", rec.Code, rec.Body.String())
				}
				return
			}
			assertAPIError(t, rec, tc.status, tc.code)
		})
	}

	workerRefs := e.workers["worker1"].do(t, http.MethodGet, "/api/references", "", false)
	if strings.Contains(workerRefs.Body.String(), `"workers"`) {
		t.Fatal("работник видит список работников")
	}
	managerRefs := e.manager.do(t, http.MethodGet, "/api/references", "", false)
	if !strings.Contains(managerRefs.Body.String(), `"workers"`) {
		t.Fatal("руководитель не видит список работников")
	}

	noCSRF := e.manager.do(t, http.MethodPost, fmt.Sprintf("/api/tasks/%d/cancel", task.ID), `{"reason":"нет токена"}`, false)
	assertAPIError(t, noCSRF, http.StatusForbidden, models.CodeCSRFInvalid)
	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/tasks/%d/cancel", task.ID), strings.NewReader(`{"reason":"чужой токен"}`))
	req.Header.Set("X-Real-IP", e.manager.ip)
	req.Header.Set(models.CSRFHeader, "not-the-token")
	req.AddCookie(&http.Cookie{Name: models.SessionCookieName, Value: e.manager.cookie})
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	assertAPIError(t, rec, http.StatusForbidden, models.CodeCSRFInvalid)
	if e.snap(t, task.ID).status != models.TaskNotStarted {
		t.Fatal("неверный CSRF изменил задачу")
	}

	removed := e.create(t, "Снятие исполнителя", []int{w1, w2}, "", "")
	removed = e.update(t, removed, "Снятие исполнителя", []int{w1})
	gone := e.workers["worker2"].do(t, http.MethodGet, fmt.Sprintf("/api/tasks/%d", removed.ID), "", false)
	assertAPIError(t, gone, http.StatusNotFound, models.CodeNotFound)
	if listHas(e.list(t, e.workers["worker2"], "/api/tasks?page_size=100"), removed.ID) {
		t.Fatal("снятый работник видит задачу в списке")
	}
	card := e.get(t, removed.ID)
	inactive := false
	for _, assignment := range card.Assignments {
		if assignment.Employee.ID == w2 && !assignment.IsActive {
			inactive = true
		}
	}
	if !inactive {
		t.Fatal("руководитель не видит снятое назначение")
	}
	if _, ok := card.activeStatus(w1); !ok {
		t.Fatal("действующий исполнитель пропал")
	}

	extraManager := e.login(t, "manager", e.password["manager"], "10.0.0.11")
	extraWorker := e.login(t, "worker1", e.password["worker"], "10.0.0.21")
	logout := extraManager.do(t, http.MethodPost, "/api/auth/logout", "", true)
	if logout.Code != http.StatusOK {
		t.Fatalf("logout %d %s", logout.Code, logout.Body.String())
	}
	me := extraManager.do(t, http.MethodGet, "/api/auth/me", "", false)
	assertAPIError(t, me, http.StatusUnauthorized, models.CodeUnauthorized)
	anonLogout := anon.do(t, http.MethodPost, "/api/auth/logout", "", true)
	assertAPIError(t, anonLogout, http.StatusUnauthorized, models.CodeUnauthorized)
	workerLogout := extraWorker.do(t, http.MethodPost, "/api/auth/logout", "", false)
	assertAPIError(t, workerLogout, http.StatusForbidden, models.CodeCSRFInvalid)
}

func (e *apiEnv) testErrorCodes(t *testing.T) {
	w1 := e.ids["worker1"]
	w2 := e.ids["worker2"]

	rec := e.loginRaw("manager", "wrong-password", "10.4.0.1")
	assertAPIError(t, rec, http.StatusUnauthorized, models.CodeInvalidCredentials)
	rec = e.loginRaw("missing-user", e.password["manager"], "10.4.0.2")
	assertAPIError(t, rec, http.StatusUnauthorized, models.CodeInvalidCredentials)

	for i := 0; i < 5; i++ {
		rec = e.loginRaw("manager", "wrong-password", "10.4.0.9")
		assertAPIError(t, rec, http.StatusUnauthorized, models.CodeInvalidCredentials)
	}
	rec = e.loginRaw("manager", e.password["manager"], "10.4.0.9")
	assertAPIError(t, rec, http.StatusTooManyRequests, models.CodeTooManyAttempts)
	rec = e.loginRaw("manager", "wrong-password", "10.4.0.10")
	assertAPIError(t, rec, http.StatusUnauthorized, models.CodeInvalidCredentials)

	rec = e.manager.do(t, http.MethodPost, "/api/tasks", e.payload("аб", []int{w1}, nil, "", ""), true)
	assertAPIError(t, rec, http.StatusBadRequest, models.CodeValidationError)
	dup := e.payload("Дубликаты исполнителей", []int{w1, w1}, nil, "", "")
	rec = e.manager.do(t, http.MethodPost, "/api/tasks", dup, true)
	assertAPIError(t, rec, http.StatusBadRequest, models.CodeValidationError)
	rec = e.manager.do(t, http.MethodPost, "/api/tasks", `{"title":"Лишнее поле","unexpected":true}`, true)
	assertAPIError(t, rec, http.StatusBadRequest, models.CodeValidationError)

	rec = e.manager.do(t, http.MethodPost, "/api/tasks", e.payload("Пустой состав", []int{}, nil, "", ""), true)
	assertAPIError(t, rec, http.StatusBadRequest, models.CodeAssigneesRequired)
	rec = e.manager.do(t, http.MethodPost, "/api/tasks", e.payload("Чужой исполнитель", []int{e.ids["manager"]}, nil, "", ""), true)
	assertAPIError(t, rec, http.StatusBadRequest, models.CodeInvalidAssignee)
	rec = e.manager.do(t, http.MethodPost, "/api/tasks", e.payload("Несуществующий", []int{999999}, nil, "", ""), true)
	assertAPIError(t, rec, http.StatusBadRequest, models.CodeInvalidAssignee)

	rec = e.manager.do(t, http.MethodGet, "/api/summary?from=2099-02-01&to=2099-01-01", "", false)
	assertAPIError(t, rec, http.StatusBadRequest, models.CodeInvalidPeriod)
	rec = e.manager.do(t, http.MethodGet, "/api/summary?from=01.01.2099&to=2099-01-02", "", false)
	assertAPIError(t, rec, http.StatusBadRequest, models.CodeInvalidPeriod)

	task := e.create(t, "Конфликты состояния", []int{w1, w2}, "", "")
	before := e.snap(t, task.ID)
	rec = e.manager.do(t, http.MethodPost, fmt.Sprintf("/api/tasks/%d/approve", task.ID), "", true)
	assertAPIError(t, rec, http.StatusConflict, models.CodeInvalidState)
	e.requireSnap(t, task.ID, before)

	rec = e.workers["worker1"].do(t, http.MethodPost, fmt.Sprintf("/api/tasks/%d/assignments/complete", task.ID), `{"comment":"рано"}`, true)
	assertAPIError(t, rec, http.StatusConflict, models.CodeInvalidState)
	e.requireSnap(t, task.ID, before)

	started := e.workers["worker1"].start(t, task.ID)
	again := e.workers["worker1"].do(t, http.MethodPost, fmt.Sprintf("/api/tasks/%d/assignments/start", task.ID), "", true)
	assertAPIError(t, again, http.StatusConflict, models.CodeInvalidState)
	if e.snap(t, task.ID).version != started.Version {
		t.Fatal("повторный старт изменил версию")
	}

	stale := started.Version + 5
	rec = e.manager.do(t, http.MethodPut, fmt.Sprintf("/api/tasks/%d", task.ID), e.payload("Другое название", []int{w1, w2}, &stale, "", ""), true)
	assertAPIError(t, rec, http.StatusConflict, models.CodeVersionConflict)
	if got := e.snap(t, task.ID); got.version != started.Version || got.title != "Конфликты состояния" {
		t.Fatalf("устаревшая версия применилась %+v", got)
	}

	removed := e.update(t, e.get(t, task.ID), "Конфликты состояния", []int{w1})
	snap := e.snap(t, task.ID)
	rec = e.manager.do(t, http.MethodPut, fmt.Sprintf("/api/tasks/%d", task.ID), e.payload("Вернуть снятого", []int{w1, w2}, &removed.Version, "", ""), true)
	assertAPIError(t, rec, http.StatusConflict, models.CodeAssigneePreviouslyRemoved)
	e.requireSnap(t, task.ID, snap)

	open := e.create(t, "Пустой состав при правке", []int{w1}, "", "")
	snap = e.snap(t, open.ID)
	rec = e.manager.do(t, http.MethodPut, fmt.Sprintf("/api/tasks/%d", open.ID), e.payload(open.Title, []int{}, &open.Version, "", ""), true)
	assertAPIError(t, rec, http.StatusBadRequest, models.CodeAssigneesRequired)
	e.requireSnap(t, open.ID, snap)

	finalTask := e.finishWorkers(t, "Уже закрыта", w1)
	approved := e.approve(t, finalTask.ID)
	if approved.Status != models.TaskDone {
		t.Fatal(approved.Status)
	}
	finalSnap := e.snap(t, approved.ID)
	rec = e.manager.do(t, http.MethodPut, fmt.Sprintf("/api/tasks/%d", approved.ID), e.payload("После подтверждения", []int{w1}, &approved.Version, "", ""), true)
	assertAPIError(t, rec, http.StatusConflict, models.CodeTaskFinalized)
	rec = e.manager.do(t, http.MethodPost, fmt.Sprintf("/api/tasks/%d/approve", approved.ID), "", true)
	assertAPIError(t, rec, http.StatusConflict, models.CodeTaskFinalized)
	rec = e.manager.do(t, http.MethodPost, fmt.Sprintf("/api/tasks/%d/cancel", approved.ID), `{"reason":"поздно"}`, true)
	assertAPIError(t, rec, http.StatusConflict, models.CodeTaskFinalized)
	rec = e.workers["worker1"].do(t, http.MethodPost, fmt.Sprintf("/api/tasks/%d/assignments/start", approved.ID), "", true)
	assertAPIError(t, rec, http.StatusConflict, models.CodeTaskFinalized)
	e.requireSnap(t, approved.ID, finalSnap)

	cancelled := e.create(t, "Отменённая задача", []int{w1}, "", "")
	cancelRec := e.manager.do(t, http.MethodPost, fmt.Sprintf("/api/tasks/%d/cancel", cancelled.ID), `{"reason":"погода"}`, true)
	if cancelRec.Code != http.StatusOK {
		t.Fatalf("cancel %d %s", cancelRec.Code, cancelRec.Body.String())
	}
	cancelledView := decodeTask(t, cancelRec)
	if cancelledView.Status != models.TaskCancelled {
		t.Fatal(cancelledView.Status)
	}
	cancelSnap := e.snap(t, cancelledView.ID)
	rec = e.manager.do(t, http.MethodPost, fmt.Sprintf("/api/tasks/%d/cancel", cancelledView.ID), "", true)
	assertAPIError(t, rec, http.StatusConflict, models.CodeTaskFinalized)
	rec = e.workers["worker1"].do(t, http.MethodPost, fmt.Sprintf("/api/tasks/%d/assignments/start", cancelledView.ID), "", true)
	assertAPIError(t, rec, http.StatusConflict, models.CodeTaskFinalized)
	e.requireSnap(t, cancelledView.ID, cancelSnap)
}

func (e *apiEnv) testRollback(t *testing.T) {
	w1 := e.ids["worker1"]
	w2 := e.ids["worker2"]
	task := e.create(t, "Откат транзакции", []int{w1, w2}, "", "")
	task = e.workers["worker1"].start(t, task.ID)
	task = e.workers["worker1"].complete(t, task.ID, "A")
	task = e.update(t, task, "Откат транзакции", []int{w1})
	before := e.snap(t, task.ID)
	history := e.historyCount(t, task.ID)

	stale := before.version
	rec := e.manager.do(t, http.MethodPut, fmt.Sprintf("/api/tasks/%d", task.ID), e.payload("Не должно сохраниться", []int{w1, w2}, &stale, "", ""), true)
	assertAPIError(t, rec, http.StatusConflict, models.CodeAssigneePreviouslyRemoved)
	e.requireSnap(t, task.ID, before)
	if got := e.historyCount(t, task.ID); got != history {
		t.Fatalf("история %d -> %d", history, got)
	}
	if !e.historySame(t, task.ID, before) {
		t.Fatal("при ошибке появилась запись истории")
	}
}

func (e *apiEnv) testOverdue(t *testing.T) {
	today := service.TodayIn(time.Now(), e.loc)
	start := models.FormatDate(today.AddDate(0, 0, -3))
	end := models.FormatDate(today.AddDate(0, 0, -1))
	task := e.create(t, "Просроченная задача", []int{e.ids["worker1"]}, start, end)
	if !task.IsOverdue || task.Status != models.TaskNotStarted {
		t.Fatalf("%+v", task)
	}
	if item := e.findListItem(t, e.manager, task.ID); !item.IsOverdue {
		t.Fatal("в списке нет признака просрочки")
	}
	if !listHas(e.list(t, e.manager, "/api/tasks?is_overdue=true&page_size=100"), task.ID) {
		t.Fatal("фильтр просрочки не показал задачу")
	}
	before := e.summary(t, "")
	rec := e.manager.do(t, http.MethodPost, fmt.Sprintf("/api/tasks/%d/cancel", task.ID), `{"reason":"срок"}`, true)
	if rec.Code != http.StatusOK {
		t.Fatalf("cancel %s", rec.Body.String())
	}
	cancelled := decodeTask(t, rec)
	if cancelled.IsOverdue || cancelled.Status != models.TaskCancelled {
		t.Fatalf("%+v", cancelled)
	}
	if listHas(e.list(t, e.manager, "/api/tasks?is_overdue=true&page_size=100"), task.ID) {
		t.Fatal("отменённая задача осталась в фильтре просрочки")
	}
	after := e.summary(t, "")
	if after.Overdue != before.Overdue-1 {
		t.Fatalf("сводка просрочки %d -> %d", before.Overdue, after.Overdue)
	}
}

func (e *apiEnv) testConcurrentApproveAndAssign(t *testing.T) {
	w1 := e.ids["worker1"]
	w2 := e.ids["worker2"]
	w3 := e.ids["worker3"]
	task := e.finishWorkers(t, "Гонка подтверждения", w1, w2)
	if task.Status != models.TaskPendingApproval {
		t.Fatal(task.Status)
	}
	body := e.payload(task.Title, []int{w1, w2, w3}, &task.Version, "", "")
	path := fmt.Sprintf("/api/tasks/%d", task.ID)
	approvePath := path + "/approve"

	var approveRec, putRec *httptest.ResponseRecorder
	ready := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-ready
		approveRec = e.manager.do(t, http.MethodPost, approvePath, "", true)
	}()
	go func() {
		defer wg.Done()
		<-ready
		putRec = e.manager.do(t, http.MethodPut, path, body, true)
	}()
	close(ready)
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("параллельные запросы не завершились")
	}

	success := 0
	if approveRec.Code == http.StatusOK {
		success++
	}
	if putRec.Code == http.StatusOK {
		success++
	}
	if success != 1 {
		t.Fatalf("approve %d %s\nput %d %s", approveRec.Code, approveRec.Body.String(), putRec.Code, putRec.Body.String())
	}
	if approveRec.Code == http.StatusOK {
		assertAPIError(t, putRec, http.StatusConflict, models.CodeTaskFinalized)
	} else {
		assertAPIError(t, approveRec, http.StatusConflict, models.CodeInvalidState)
	}

	got := e.get(t, task.ID)
	for _, assignment := range got.Assignments {
		if assignment.IsActive && assignment.Status != models.AssignmentCompleted && got.Status == models.TaskDone {
			t.Fatalf("задача подтверждена с незавершённым исполнителем %+v", got.Assignments)
		}
	}
	if got.Status == models.TaskDone {
		if got.Progress.Completed != got.Progress.Total {
			t.Fatalf("прогресс подтверждённой задачи %+v", got.Progress)
		}
		return
	}
	if got.Status != models.TaskInProgress {
		t.Fatalf("после гонки статус %s", got.Status)
	}
	if st, ok := got.activeStatus(w3); !ok || st != models.AssignmentNotStarted {
		t.Fatalf("новый исполнитель %+v", got.Assignments)
	}
}

func (e *apiEnv) finishWorkers(t *testing.T, title string, employeeIDs ...int) taskView {
	t.Helper()
	task := e.create(t, title, employeeIDs, "", "")
	byID := map[int]string{}
	for login, id := range e.ids {
		byID[id] = login
	}
	for _, id := range employeeIDs {
		login := byID[id]
		task = e.workers[login].start(t, task.ID)
		task = e.workers[login].complete(t, task.ID, "Готово")
	}
	if task.Status != models.TaskPendingApproval {
		t.Fatalf("%s: %s", title, task.Status)
	}
	return e.get(t, task.ID)
}

func (e *apiEnv) create(t *testing.T, title string, assignees []int, start, end string) taskView {
	t.Helper()
	rec := e.manager.do(t, http.MethodPost, "/api/tasks", e.payload(title, assignees, nil, start, end), true)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create %d %s", rec.Code, rec.Body.String())
	}
	return decodeTask(t, rec)
}

func (e *apiEnv) update(t *testing.T, current taskView, title string, assignees []int) taskView {
	t.Helper()
	rec := e.manager.do(t, http.MethodPut, fmt.Sprintf("/api/tasks/%d", current.ID), e.payload(title, assignees, &current.Version, "", ""), true)
	if rec.Code != http.StatusOK {
		t.Fatalf("update %d %s", rec.Code, rec.Body.String())
	}
	return decodeTask(t, rec)
}

func (e *apiEnv) get(t *testing.T, id int) taskView {
	t.Helper()
	rec := e.manager.do(t, http.MethodGet, fmt.Sprintf("/api/tasks/%d", id), "", false)
	if rec.Code != http.StatusOK {
		t.Fatalf("get %d %s", rec.Code, rec.Body.String())
	}
	return decodeTask(t, rec)
}

func (e *apiEnv) approve(t *testing.T, id int) taskView {
	t.Helper()
	rec := e.manager.do(t, http.MethodPost, fmt.Sprintf("/api/tasks/%d/approve", id), "", true)
	if rec.Code != http.StatusOK {
		t.Fatalf("approve %d %s", rec.Code, rec.Body.String())
	}
	return decodeTask(t, rec)
}

func (s session) start(t *testing.T, id int) taskView {
	t.Helper()
	rec := s.do(t, http.MethodPost, fmt.Sprintf("/api/tasks/%d/assignments/start", id), "", true)
	if rec.Code != http.StatusOK {
		t.Fatalf("start %d %s", rec.Code, rec.Body.String())
	}
	return decodeTask(t, rec)
}

func (s session) complete(t *testing.T, id int, comment string) taskView {
	t.Helper()
	body, err := json.Marshal(map[string]string{"comment": comment})
	if err != nil {
		t.Fatal(err)
	}
	rec := s.do(t, http.MethodPost, fmt.Sprintf("/api/tasks/%d/assignments/complete", id), string(body), true)
	if rec.Code != http.StatusOK {
		t.Fatalf("complete %d %s", rec.Code, rec.Body.String())
	}
	return decodeTask(t, rec)
}

func (e *apiEnv) summary(t *testing.T, query string) models.Summary {
	t.Helper()
	path := "/api/summary"
	if query != "" {
		path += query
	}
	rec := e.manager.do(t, http.MethodGet, path, "", false)
	if rec.Code != http.StatusOK {
		t.Fatalf("summary %d %s", rec.Code, rec.Body.String())
	}
	var summary models.Summary
	if err := json.Unmarshal(rec.Body.Bytes(), &summary); err != nil {
		t.Fatal(err)
	}
	return summary
}

func (e *apiEnv) list(t *testing.T, s session, path string) []listItem {
	t.Helper()
	rec := s.do(t, http.MethodGet, path, "", false)
	if rec.Code != http.StatusOK {
		t.Fatalf("list %d %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Items []listItem `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("%v %s", err, rec.Body.String())
	}
	return body.Items
}

func (e *apiEnv) findListItem(t *testing.T, s session, id int) listItem {
	t.Helper()
	for _, item := range e.list(t, s, "/api/tasks?page_size=100") {
		if item.ID == id {
			return item
		}
	}
	t.Fatalf("задача %d не найдена в списке", id)
	return listItem{}
}

func (e *apiEnv) payload(title string, assignees []int, version *int, start, end string) string {
	if start == "" {
		start = "2099-01-01"
	}
	if end == "" {
		end = "2099-01-10"
	}
	if assignees == nil {
		assignees = []int{}
	}
	body := map[string]any{
		"title":              title,
		"description":        "Проверка API",
		"plot_id":            e.plotID,
		"work_type_id":       e.workID,
		"planned_start_date": start,
		"planned_end_date":   end,
		"assignee_ids":       assignees,
	}
	if version != nil {
		body["version"] = *version
	}
	raw, err := json.Marshal(body)
	if err != nil {
		panic(err)
	}
	return string(raw)
}

func (e *apiEnv) loadRefs(t *testing.T) {
	t.Helper()
	rec := e.manager.do(t, http.MethodGet, "/api/references", "", false)
	if rec.Code != http.StatusOK {
		t.Fatalf("references %s", rec.Body.String())
	}
	var refs struct {
		Plots     []models.NamedRef  `json:"plots"`
		WorkTypes []models.NamedRef  `json:"work_types"`
		Workers   []models.WorkerRef `json:"workers"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &refs); err != nil {
		t.Fatal(err)
	}
	if len(refs.Plots) < 4 || len(refs.WorkTypes) < 5 || len(refs.Workers) < 4 {
		t.Fatalf("справочники %+v", refs)
	}
	e.plotID = refs.Plots[0].ID
	e.workID = refs.WorkTypes[0].ID
	byName := map[string]int{}
	for _, worker := range refs.Workers {
		byName[worker.FullName] = worker.ID
	}
	names := map[string]string{
		"worker1": "Петров Пётр Петрович",
		"worker2": "Сидоров Сергей Сергеевич",
		"worker3": "Кузнецова Анна Сергеевна",
		"worker4": "Смирнов Алексей Николаевич",
	}
	for login, name := range names {
		id, ok := byName[name]
		if !ok || id != e.ids[login] {
			t.Fatalf("работник %s id %d в справочнике %d", login, e.ids[login], id)
		}
	}
}

func (e *apiEnv) login(t *testing.T, login, password, ip string) session {
	t.Helper()
	rec := e.loginRaw(login, password, ip)
	if rec.Code != http.StatusOK {
		t.Fatalf("login %s: %d %s", login, rec.Code, rec.Body.String())
	}
	return e.sessionFrom(t, rec, ip)
}

func (e *apiEnv) loginRaw(login, password, ip string) *httptest.ResponseRecorder {
	body, _ := json.Marshal(map[string]string{"login": login, "password": password})
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(string(body)))
	req.Header.Set("X-Real-IP", ip)
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	return rec
}

func (e *apiEnv) sessionFrom(t *testing.T, rec *httptest.ResponseRecorder, ip string) session {
	t.Helper()
	var user struct {
		ID   int    `json:"id"`
		CSRF string `json:"csrf_token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &user); err != nil {
		t.Fatal(err)
	}
	var cookie string
	for _, c := range rec.Result().Cookies() {
		if c.Name == models.SessionCookieName {
			cookie = c.Value
		}
	}
	if cookie == "" || user.CSRF == "" || user.ID == 0 {
		t.Fatalf("сессия не выдана: %s", rec.Body.String())
	}
	return session{handler: e.handler, cookie: cookie, csrf: user.CSRF, ip: ip, userID: user.ID}
}

func (s session) do(t *testing.T, method, path, body string, withCSRF bool) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if s.ip != "" {
		req.Header.Set("X-Real-IP", s.ip)
	}
	if s.cookie != "" {
		req.AddCookie(&http.Cookie{Name: models.SessionCookieName, Value: s.cookie})
	}
	if withCSRF {
		req.Header.Set(models.CSRFHeader, s.csrf)
	}
	rec := httptest.NewRecorder()
	s.handler.ServeHTTP(rec, req)
	return rec
}

func (e *apiEnv) snap(t *testing.T, id int) taskSnap {
	t.Helper()
	var snap taskSnap
	err := e.pool.QueryRow(context.Background(), `
		SELECT t.version, t.title, t.status,
		       (SELECT COUNT(*) FROM task_history h WHERE h.task_id = t.id)
		FROM tasks t WHERE t.id = $1`, id).Scan(&snap.version, &snap.title, &snap.status, &snap.history)
	if err != nil {
		t.Fatal(err)
	}
	return snap
}

func (e *apiEnv) requireSnap(t *testing.T, id int, before taskSnap) {
	t.Helper()
	got := e.snap(t, id)
	if got != before {
		t.Fatalf("снимок изменился: было %+v стало %+v", before, got)
	}
}

func (e *apiEnv) historyCount(t *testing.T, id int) int {
	t.Helper()
	return e.snap(t, id).history
}

func (e *apiEnv) historySame(t *testing.T, id int, before taskSnap) bool {
	t.Helper()
	return e.historyCount(t, id) == before.history
}

func (tv taskView) activeStatus(employeeID int) (string, bool) {
	for _, assignment := range tv.Assignments {
		if assignment.IsActive && assignment.Employee.ID == employeeID {
			return assignment.Status, true
		}
	}
	return "", false
}

func (tv taskView) commentOf(employeeID int) *string {
	for _, assignment := range tv.Assignments {
		if assignment.Employee.ID == employeeID {
			return assignment.Comment
		}
	}
	return nil
}

func listHas(items []listItem, id int) bool {
	for _, item := range items {
		if item.ID == id {
			return true
		}
	}
	return false
}

func decodeTask(t *testing.T, rec *httptest.ResponseRecorder) taskView {
	t.Helper()
	var task taskView
	if err := json.Unmarshal(rec.Body.Bytes(), &task); err != nil {
		t.Fatalf("%v %s", err, rec.Body.String())
	}
	return task
}

func assertAPIError(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	assertCode(t, rec, status, code)
	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(body.Error) == "" {
		t.Fatal("пустое сообщение об ошибке")
	}
}

func countAppTables(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	var n int
	err := pool.QueryRow(context.Background(), `
		SELECT COUNT(*) FROM information_schema.tables
		WHERE table_schema = 'public'
		  AND table_name IN (
		      'roles', 'employees', 'sessions', 'plots', 'work_types',
		      'tasks', 'task_assignments', 'task_history'
		  )`).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func migrateDown(pool *pgxpool.Pool) error {
	sqlDB := stdlib.OpenDB(*pool.Config().ConnConfig.Copy())
	driver, err := pgxmigrate.WithInstance(sqlDB, &pgxmigrate.Config{
		MultiStatementEnabled: true,
		MultiStatementMaxSize: 10 << 20,
	})
	if err != nil {
		_ = sqlDB.Close()
		return fmt.Errorf("инициализация отката миграций: %w", err)
	}
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		_ = driver.Close()
		return fmt.Errorf("чтение миграций: %w", err)
	}
	m, err := migrate.NewWithInstance("iofs", src, "pgx5", driver)
	if err != nil {
		_ = src.Close()
		_ = driver.Close()
		return fmt.Errorf("создание мигратора: %w", err)
	}
	downErr := m.Down()
	srcErr, dbErr := m.Close()
	if downErr != nil {
		return fmt.Errorf("откат миграций: %w", downErr)
	}
	if srcErr != nil {
		return fmt.Errorf("закрытие источника миграций: %w", srcErr)
	}
	if dbErr != nil {
		return fmt.Errorf("закрытие соединения миграций: %w", dbErr)
	}
	return nil
}

func startPostgresContainer(t *testing.T) string {
	t.Helper()
	ctx := context.Background()
	container, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		t.Fatalf("запуск PostgreSQL: %v", err)
	}
	t.Cleanup(func() {
		if err := container.Terminate(context.Background()); err != nil {
			t.Logf("остановка PostgreSQL: %v", err)
		}
	})
	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("строка подключения тестовой БД: %v", err)
	}
	return dsn
}

func provisionDatabase(ctx context.Context, dsn string) (string, func(), error) {
	raw, err := url.Parse(dsn)
	if err != nil {
		return "", nil, err
	}
	buf := make([]byte, 6)
	if _, err := rand.Read(buf); err != nil {
		return "", nil, err
	}
	name := "agrotech_it_" + hex.EncodeToString(buf)
	ident := pgx.Identifier{name}.Sanitize()

	admin := *raw
	admin.Path = "/postgres"
	adminDSN := admin.String()
	conn, err := pgx.Connect(ctx, adminDSN)
	if err != nil {
		adminDSN = dsn
		conn, err = pgx.Connect(ctx, dsn)
		if err != nil {
			return "", nil, errors.New("не удалось подключиться к серверу тестовой БД")
		}
	}
	if _, err := conn.Exec(ctx, "CREATE DATABASE "+ident); err != nil {
		_ = conn.Close(ctx)
		return "", nil, fmt.Errorf("не удалось создать тестовую БД: %w", err)
	}
	if err := conn.Close(ctx); err != nil {
		return "", nil, err
	}
	next := *raw
	next.Path = "/" + name
	drop := func() {
		c, err := pgx.Connect(context.Background(), adminDSN)
		if err != nil {
			return
		}
		defer c.Close(context.Background())
		_, _ = c.Exec(context.Background(), "DROP DATABASE IF EXISTS "+ident+" WITH (FORCE)")
	}
	return next.String(), drop, nil
}

func randomSecret() (string, error) {
	buf := make([]byte, 18)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
