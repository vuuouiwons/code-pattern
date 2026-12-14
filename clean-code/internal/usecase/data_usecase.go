package usecase

import (
	"context"
	"fmt"

	"clean-code/internal/domain"
)

type dataUseCase struct {
	dataRepo domain.DataRepository
}

// NewDataUseCase creates a new domain.DataUseCase backed only by domain abstractions.
func NewDataUseCase(dataRepo domain.DataRepository) domain.DataUseCase {
	return &dataUseCase{
		dataRepo: dataRepo,
	}
}

// BulkCreate inserts multiple Data items in a single batch.
func (uc *dataUseCase) BulkCreate(ctx context.Context, items []domain.Data) ([]domain.Data, error) {
	if len(items) == 0 {
		return nil, fmt.Errorf("%w: at least one data item is required", domain.ErrInvalidInput)
	}
	return uc.dataRepo.BulkCreate(ctx, items)
}

// GetAll retrieves all Data records.
func (uc *dataUseCase) GetAll(ctx context.Context) ([]domain.Data, error) {
	return uc.dataRepo.FindAll(ctx)
}

// GetByID retrieves a single Data record strictly by its primary key ID.
func (uc *dataUseCase) GetByID(ctx context.Context, id uint) (*domain.Data, error) {
	if id == 0 {
		return nil, fmt.Errorf("%w: id must be greater than zero", domain.ErrInvalidInput)
	}
	return uc.dataRepo.FindByID(ctx, id)
}

// BulkUpdate atomically updates multiple Data records strictly by ID.
func (uc *dataUseCase) BulkUpdate(ctx context.Context, items []domain.Data) ([]domain.Data, error) {
	if len(items) == 0 {
		return nil, fmt.Errorf("%w: at least one data item is required", domain.ErrInvalidInput)
	}
	for _, item := range items {
		if item.ID == 0 {
			return nil, fmt.Errorf("%w: every item must have a valid id", domain.ErrInvalidInput)
		}
	}
	return uc.dataRepo.BulkUpdate(ctx, items)
}

// BulkDelete deletes Data records matching the given IDs and returns the deleted row count.
func (uc *dataUseCase) BulkDelete(ctx context.Context, ids []uint) (int64, error) {
	if len(ids) == 0 {
		return 0, fmt.Errorf("%w: at least one id is required", domain.ErrInvalidInput)
	}
	for _, id := range ids {
		if id == 0 {
			return 0, fmt.Errorf("%w: all ids must be greater than zero", domain.ErrInvalidInput)
		}
	}
	return uc.dataRepo.BulkDelete(ctx, ids)
}
