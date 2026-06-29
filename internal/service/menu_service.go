package service

import (
	"context"
	"my-go-app/internal/model"
	"my-go-app/internal/repository"

	"github.com/google/uuid"
)

// MenuService sits between handler and repo.
// Right now it's thin — but this is where you'd add business rules
// (e.g. "can't deactivate a category if items are still active").
// Same rationale as a C# service/application layer.

type MenuService struct {
	repo *repository.MenuRepository
}

func NewMenuService(repo *repository.MenuRepository) *MenuService {
	return &MenuService{repo: repo}
}

func (s *MenuService) GetAll(ctx context.Context) ([]model.MenuItem, error) {
	return s.repo.GetAll(ctx)
}

func (s *MenuService) GetByID(ctx context.Context, id uuid.UUID) (*model.MenuItem, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *MenuService) UpdateQtyAndAvailability(ctx context.Context, id uuid.UUID, req model.UpdateMenuRequest) error {
	// Begin a transaction — like DbContext.Database.BeginTransaction() in EF Core
	db := s.repo // we'll need the db exposed; see note in repo
	_ = db

	// For a single-table update, a tx isn't strictly necessary,
	// but keeping it consistent with the order pattern is good practice.
	return s.repo.UpdateQtyAndAvailabilityNoTx(ctx, id, req.Qty)
}
