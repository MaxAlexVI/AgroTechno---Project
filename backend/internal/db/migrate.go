package db

import (
	"errors"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	pgxmigrate "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/MaxAlexVI/AgroTechno---Project/backend/migrations"
)

// Migrate применяет встроенные SQL-миграции (golang-migrate Up).
// Повторный запуск при уже применённой схеме не считается ошибкой.
func Migrate(pool *pgxpool.Pool) error {
	sqlDB := stdlib.OpenDB(*pool.Config().ConnConfig.Copy())

	driver, err := pgxmigrate.WithInstance(sqlDB, &pgxmigrate.Config{
		MultiStatementEnabled: true,
		MultiStatementMaxSize: 10 << 20,
	})
	if err != nil {
		_ = sqlDB.Close()
		return fmt.Errorf("инициализация миграций: %w", err)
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

	upErr := m.Up()
	srcErr, dbErr := m.Close()
	if upErr != nil && !errors.Is(upErr, migrate.ErrNoChange) {
		return fmt.Errorf("применение миграций: %w", upErr)
	}
	if srcErr != nil {
		return fmt.Errorf("закрытие источника миграций: %w", srcErr)
	}
	if dbErr != nil {
		return fmt.Errorf("закрытие соединения миграций: %w", dbErr)
	}
	return nil
}
