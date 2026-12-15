package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/db"
	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/models"
)

// ErrNotFound — запись отсутствует. Сервис превращает её в ответ API.
var ErrNotFound = errors.New("not found")

// ErrAssigneeTaken — пара task_id + employee_id уже есть (в том числе снятое назначение).
var ErrAssigneeTaken = errors.New("assignee taken")

// ErrBadReference — участок или тип работы отсутствует.
var ErrBadReference = errors.New("bad reference")

// ErrStateRejected — условный UPDATE не затронул строку.
var ErrStateRejected = errors.New("state rejected")

// Querier — пул соединений или транзакция.
type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// Store выполняет параметризованные SQL-запросы.
type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// Pool выполняет чтение вне транзакции изменения задачи.
func (s *Store) Pool() Querier { return s.pool }

// InTx выполняет fn в одной транзакции. Ошибка откатывает все изменения.
func (s *Store) InTx(ctx context.Context, fn func(Querier) error) error {
	return db.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		return fn(tx)
	})
}

func (s *Store) FindEmployeeByLogin(ctx context.Context, login string) (models.Employee, error) {
	var emp models.Employee
	err := s.pool.QueryRow(ctx, `
		SELECT e.id, e.full_name, e.login, e.password_hash, r.code
		FROM employees e
		JOIN roles r ON r.id = e.role_id
		WHERE e.login = $1`, login).Scan(&emp.ID, &emp.FullName, &emp.Login, &emp.PasswordHash, &emp.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Employee{}, ErrNotFound
	}
	if err != nil {
		return models.Employee{}, fmt.Errorf("поиск сотрудника по логину: %w", err)
	}
	return emp, nil
}

func (s *Store) CreateSession(ctx context.Context, session models.NewSession) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO sessions (id, employee_id, csrf_token, expires_at)
		VALUES ($1, $2, $3, $4)`,
		session.ID, session.EmployeeID, session.CSRFToken, session.ExpiresAt)
	if err != nil {
		return fmt.Errorf("создание сессии: %w", err)
	}
	return nil
}

func (s *Store) FindSession(ctx context.Context, id string) (models.StoredSession, error) {
	var stored models.StoredSession
	err := s.pool.QueryRow(ctx, `
		SELECT s.id, s.csrf_token, s.expires_at, e.id, e.full_name, e.login, r.code
		FROM sessions s
		JOIN employees e ON e.id = s.employee_id
		JOIN roles r ON r.id = e.role_id
		WHERE s.id = $1`, id).Scan(
		&stored.Principal.SessionID,
		&stored.Principal.CSRFToken,
		&stored.ExpiresAt,
		&stored.Principal.ID,
		&stored.Principal.FullName,
		&stored.Principal.Login,
		&stored.Principal.Role,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.StoredSession{}, ErrNotFound
	}
	if err != nil {
		return models.StoredSession{}, fmt.Errorf("поиск сессии: %w", err)
	}
	return stored, nil
}

func (s *Store) DeleteSession(ctx context.Context, id string) error {
	if _, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE id = $1`, id); err != nil {
		return fmt.Errorf("удаление сессии: %w", err)
	}
	return nil
}

func (s *Store) DeleteExpiredSessions(ctx context.Context, now time.Time) (int64, error) {
	tag, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE expires_at <= $1`, now)
	if err != nil {
		return 0, fmt.Errorf("удаление просроченных сессий: %w", err)
	}
	return tag.RowsAffected(), nil
}

func (s *Store) ListPlots(ctx context.Context) ([]models.NamedRef, error) {
	return listNamed(ctx, s.pool, `SELECT id, name FROM plots ORDER BY id`)
}

func (s *Store) ListWorkTypes(ctx context.Context) ([]models.NamedRef, error) {
	return listNamed(ctx, s.pool, `SELECT id, name FROM work_types ORDER BY id`)
}

func (s *Store) ListWorkers(ctx context.Context) ([]models.WorkerRef, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT e.id, e.full_name
		FROM employees e
		JOIN roles r ON r.id = e.role_id
		WHERE r.code = $1
		ORDER BY e.id`, models.RoleWorker)
	if err != nil {
		return nil, fmt.Errorf("список работников: %w", err)
	}
	defer rows.Close()

	workers := []models.WorkerRef{}
	for rows.Next() {
		var w models.WorkerRef
		if err := rows.Scan(&w.ID, &w.FullName); err != nil {
			return nil, fmt.Errorf("чтение работника: %w", err)
		}
		workers = append(workers, w)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("список работников: %w", err)
	}
	return workers, nil
}

func listNamed(ctx context.Context, pool *pgxpool.Pool, query string) ([]models.NamedRef, error) {
	rows, err := pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("список справочника: %w", err)
	}
	defer rows.Close()

	items := []models.NamedRef{}
	for rows.Next() {
		var item models.NamedRef
		if err := rows.Scan(&item.ID, &item.Name); err != nil {
			return nil, fmt.Errorf("чтение справочника: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("список справочника: %w", err)
	}
	return items, nil
}
