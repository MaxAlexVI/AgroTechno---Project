package db

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

// passwordHashCost — стоимость bcrypt не ниже 10 (раздел 7.5 ТЗ).
const passwordHashCost = 10

type seedUser struct {
	fullName     string
	login        string
	passwordHash string
	role         string
}

// Seed идемпотентно заполняет роли, участки, типы работ и тестовых пользователей.
// Пустые SEED_MANAGER_PASSWORD или SEED_WORKER_PASSWORD не останавливают процесс:
// пользователи пропускаются, в лог пишется ошибка. Существующие строки не перезаписываются.
func Seed(ctx context.Context, pool *pgxpool.Pool, managerPassword, workerPassword string, log *slog.Logger) error {
	var users []seedUser
	if reason := userSeedSkipReason(managerPassword, workerPassword); reason != "" {
		log.Error(reason)
	} else {
		seeded, err := buildSeedUsers(managerPassword, workerPassword)
		if err != nil {
			return err
		}
		users = seeded
	}

	return WithTx(ctx, pool, func(tx pgx.Tx) error {
		if err := seedReferences(ctx, tx); err != nil {
			return err
		}
		if len(users) == 0 {
			return verifyReferences(ctx, tx)
		}
		if err := seedEmployees(ctx, tx, users); err != nil {
			return err
		}
		return verifySeed(ctx, tx)
	})
}

func userSeedSkipReason(managerPassword, workerPassword string) string {
	var missing []string
	if strings.TrimSpace(managerPassword) == "" {
		missing = append(missing, "SEED_MANAGER_PASSWORD")
	}
	if strings.TrimSpace(workerPassword) == "" {
		missing = append(missing, "SEED_WORKER_PASSWORD")
	}
	if len(missing) == 0 {
		return ""
	}
	return "сидирование пользователей пропущено: не заданы " + strings.Join(missing, " и ")
}

func buildSeedUsers(managerPassword, workerPassword string) ([]seedUser, error) {
	managerHash, err := bcrypt.GenerateFromPassword([]byte(managerPassword), passwordHashCost)
	if err != nil {
		return nil, fmt.Errorf("хеширование пароля руководителя: %w", err)
	}
	workerHash, err := bcrypt.GenerateFromPassword([]byte(workerPassword), passwordHashCost)
	if err != nil {
		return nil, fmt.Errorf("хеширование пароля работников: %w", err)
	}
	return []seedUser{
		{fullName: "Иванов Иван Иванович", login: "manager", passwordHash: string(managerHash), role: "manager"},
		{fullName: "Петров Пётр Петрович", login: "worker1", passwordHash: string(workerHash), role: "worker"},
		{fullName: "Сидоров Сергей Сергеевич", login: "worker2", passwordHash: string(workerHash), role: "worker"},
		{fullName: "Кузнецова Анна Сергеевна", login: "worker3", passwordHash: string(workerHash), role: "worker"},
		{fullName: "Смирнов Алексей Николаевич", login: "worker4", passwordHash: string(workerHash), role: "worker"},
	}, nil
}

func seedReferences(ctx context.Context, tx pgx.Tx) error {
	if _, err := tx.Exec(ctx, `
		INSERT INTO roles (code, name) VALUES
			('manager', 'Руководитель'),
			('worker', 'Работник')
		ON CONFLICT (code) DO NOTHING`); err != nil {
		return fmt.Errorf("сидирование ролей: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO plots (name) VALUES
			('Поле №1'),
			('Поле №2'),
			('Теплица'),
			('Склад')
		ON CONFLICT (name) DO NOTHING`); err != nil {
		return fmt.Errorf("сидирование участков: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO work_types (name) VALUES
			('Вспашка'),
			('Посев'),
			('Полив'),
			('Уборка урожая'),
			('Обслуживание техники')
		ON CONFLICT (name) DO NOTHING`); err != nil {
		return fmt.Errorf("сидирование типов работ: %w", err)
	}
	return nil
}

func seedEmployees(ctx context.Context, tx pgx.Tx, users []seedUser) error {
	for _, u := range users {
		var roleID int
		err := tx.QueryRow(ctx, `SELECT id FROM roles WHERE code = $1`, u.role).Scan(&roleID)
		if err != nil {
			return fmt.Errorf("роль %s для пользователя %s: %w", u.role, u.login, err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO employees (full_name, login, password_hash, role_id)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (login) DO NOTHING`,
			u.fullName, u.login, u.passwordHash, roleID); err != nil {
			return fmt.Errorf("сидирование пользователя %s: %w", u.login, err)
		}
	}
	return nil
}

func verifyReferences(ctx context.Context, tx pgx.Tx) error {
	if err := expectAtLeast(ctx, tx, `SELECT count(*) FROM roles`, 2); err != nil {
		return fmt.Errorf("проверки ролей: %w", err)
	}
	if err := expectAtLeast(ctx, tx, `SELECT count(*) FROM plots`, 4); err != nil {
		return fmt.Errorf("проверки участков: %w", err)
	}
	if err := expectAtLeast(ctx, tx, `SELECT count(*) FROM work_types`, 5); err != nil {
		return fmt.Errorf("проверки типов работ: %w", err)
	}
	return nil
}

func verifySeed(ctx context.Context, tx pgx.Tx) error {
	if err := verifyReferences(ctx, tx); err != nil {
		return err
	}
	if err := expectAtLeast(ctx, tx, `SELECT count(*) FROM employees`, 5); err != nil {
		return fmt.Errorf("проверки сотрудников: %w", err)
	}
	return nil
}

func expectAtLeast(ctx context.Context, tx pgx.Tx, query string, min int) error {
	var n int
	if err := tx.QueryRow(ctx, query).Scan(&n); err != nil {
		return err
	}
	if n < min {
		return fmt.Errorf("ожидалось не меньше %d записей, получено %d", min, n)
	}
	return nil
}
