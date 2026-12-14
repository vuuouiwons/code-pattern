package repository

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"service-repository-controller/internal/model"
)

// DataRepository defines persistence operations for Data entities.
type DataRepository interface {
	BulkCreate(ctx context.Context, records []model.Data) ([]model.Data, error)
	FindAll(ctx context.Context) ([]model.Data, error)
	FindByID(ctx context.Context, id uint) (*model.Data, error)
	BulkUpdate(ctx context.Context, records []model.Data) ([]model.Data, error)
	BulkDelete(ctx context.Context, ids []uint) (int64, error)
}

type dataRepository struct {
	db *gorm.DB
}

// NewDataRepository returns a GORM-backed DataRepository.
func NewDataRepository(db *gorm.DB) DataRepository {
	return &dataRepository{db: db}
}

func (r *dataRepository) BulkCreate(ctx context.Context, records []model.Data) ([]model.Data, error) {
	if err := r.db.WithContext(ctx).Create(&records).Error; err != nil {
		return nil, err
	}
	return records, nil
}

func (r *dataRepository) FindAll(ctx context.Context) ([]model.Data, error) {
	var records []model.Data
	if err := r.db.WithContext(ctx).Order("id ASC").Find(&records).Error; err != nil {
		return nil, err
	}
	return records, nil
}

func (r *dataRepository) FindByID(ctx context.Context, id uint) (*model.Data, error) {
	var record model.Data
	if err := r.db.WithContext(ctx).First(&record, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &record, nil
}

func (r *dataRepository) BulkUpdate(ctx context.Context, records []model.Data) ([]model.Data, error) {
	updated := make([]model.Data, 0, len(records))

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, item := range records {
			updates := map[string]interface{}{
				"data1": item.Data1,
				"data2": item.Data2,
				"data3": item.Data3,
			}

			result := tx.Model(&model.Data{}).Where("id = ?", item.ID).Updates(updates)
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return fmt.Errorf("data id %d: %w", item.ID, ErrNotFound)
			}

			updated = append(updated, model.Data{
				ID:    item.ID,
				Data1: item.Data1,
				Data2: item.Data2,
				Data3: item.Data3,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (r *dataRepository) BulkDelete(ctx context.Context, ids []uint) (int64, error) {
	result := r.db.WithContext(ctx).Delete(&model.Data{}, ids)
	if result.Error != nil {
		return 0, result.Error
	}
	return result.RowsAffected, nil
}
