package service

import (
	"context"
	"fmt"

	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/models"
)

type referenceStore interface {
	ListPlots(ctx context.Context) ([]models.NamedRef, error)
	ListWorkTypes(ctx context.Context) ([]models.NamedRef, error)
	ListWorkers(ctx context.Context) ([]models.WorkerRef, error)
}

// ReferenceService отдаёт справочники. Список работников — только руководителю.
type ReferenceService struct {
	store referenceStore
}

func NewReferenceService(store referenceStore) *ReferenceService {
	return &ReferenceService{store: store}
}

func (s *ReferenceService) List(ctx context.Context, role string) (models.ReferenceList, error) {
	plots, err := s.store.ListPlots(ctx)
	if err != nil {
		return models.ReferenceList{}, fmt.Errorf("участки: %w", err)
	}
	workTypes, err := s.store.ListWorkTypes(ctx)
	if err != nil {
		return models.ReferenceList{}, fmt.Errorf("типы работ: %w", err)
	}
	list := models.ReferenceList{Plots: plots, WorkTypes: workTypes}
	if role != models.RoleManager {
		return list, nil
	}
	workers, err := s.store.ListWorkers(ctx)
	if err != nil {
		return models.ReferenceList{}, fmt.Errorf("работники: %w", err)
	}
	list.Workers = workers
	list.ForManager = true
	return list, nil
}
