package service

import (
	"context"
	"fmt"
)

type pinger interface {
	Ping(ctx context.Context) error
}

// HealthService проверяет доступность базы для GET /api/health.
type HealthService struct {
	db pinger
}

func NewHealthService(db pinger) *HealthService {
	return &HealthService{db: db}
}

func (s *HealthService) Check(ctx context.Context) error {
	if err := s.db.Ping(ctx); err != nil {
		return fmt.Errorf("проверка базы данных: %w", err)
	}
	return nil
}
