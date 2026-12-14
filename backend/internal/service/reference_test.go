package service

import (
	"context"
	"testing"

	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/models"
)

func TestReferenceListHidesWorkersFromWorker(t *testing.T) {
	store := refStore{}
	svc := NewReferenceService(store)

	worker, err := svc.List(context.Background(), models.RoleWorker)
	if err != nil {
		t.Fatal(err)
	}
	if worker.ForManager || worker.Workers != nil {
		t.Fatalf("worker list: %+v", worker)
	}
	if len(worker.Plots) != 1 || len(worker.WorkTypes) != 1 {
		t.Fatalf("%+v", worker)
	}

	manager, err := svc.List(context.Background(), models.RoleManager)
	if err != nil {
		t.Fatal(err)
	}
	if !manager.ForManager || len(manager.Workers) != 1 || manager.Workers[0].FullName != "Петров Пётр Петрович" {
		t.Fatalf("%+v", manager)
	}
}

type refStore struct{}

func (refStore) ListPlots(context.Context) ([]models.NamedRef, error) {
	return []models.NamedRef{{ID: 1, Name: "Поле №1"}}, nil
}

func (refStore) ListWorkTypes(context.Context) ([]models.NamedRef, error) {
	return []models.NamedRef{{ID: 1, Name: "Вспашка"}}, nil
}

func (refStore) ListWorkers(context.Context) ([]models.WorkerRef, error) {
	return []models.WorkerRef{{ID: 2, FullName: "Петров Пётр Петрович"}}, nil
}
