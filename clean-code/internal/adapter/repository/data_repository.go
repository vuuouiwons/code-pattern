package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"clean-code/internal/domain"
)

type gormDataRepository struct {
	db *gorm.DB
}

// NewDataRepository returns a GORM-backed implementation of domain.DataRepository.
func NewDataRepository(db *gorm.DB) domain.DataRepository {
	return &gormDataRepository{db: db}
}

// BulkCreate inserts all records in a single batch query.
func (r *gormDataRepository) BulkCreate(ctx context.Context, items []domain.Data) ([]domain.Data, error) {
	models := make([]DataModel, len(items))
	for i, item := range items {
		models[i] = fromDomainData(item)
	}

	if err := r.db.WithContext(ctx).Create(&models).Error; err != nil {
		return nil, err
	}

	created := make([]domain.Data, len(models))
	for i, m := range models {
		created[i] = m.toDomain()
	}
	return created, nil
}

// FindAll retrieves all Data records ordered by primary key.
func (r *gormDataRepository) FindAll(ctx context.Context) ([]domain.Data, error) {
	var models []DataModel
	if err := r.db.WithContext(ctx).Order("id ASC").Find(&models).Error; err != nil {
		return nil, err
	}

	result := make([]domain.Data, 0, len(models))
	for _, m := range models {
		result = append(result, m.toDomain())
	}
	return result, nil
}

// FindByID retrieves a single Data record strictly by primary key ID.
func (r *gormDataRepository) FindByID(ctx context.Context, id uint) (*domain.Data, error) {
	var model DataModel
	if err := r.db.WithContext(ctx).First(&model, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	entity := model.toDomain()
	return &entity, nil
}

// BulkUpdate atomically updates all target records by ID inside a single transaction.
// If any target ID does not exist, the transaction is rolled back and domain.ErrNotFound is returned.
func (r *gormDataRepository) BulkUpdate(ctx context.Context, items []domain.Data) ([]domain.Data, error) {
	updated := make([]domain.Data, 0, len(items))

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, item := range items {
			res := tx.Model(&DataModel{}).
				Where("id = ?", item.ID).
				Updates(map[string]any{
					"data1": item.Data1,
					"data2": item.Data2,
					"data3": item.Data3,
				})
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return domain.ErrNotFound
			}
			updated = append(updated, item)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return updated, nil
}

// BulkDelete deletes matching records strictly by primary key IDs and returns RowsAffected.
func (r *gormDataRepository) BulkDelete(ctx context.Context, ids []uint) (int64, error) {
	res := r.db.WithContext(ctx).Delete(&DataModel{}, ids)
	if res.Error != nil {
		return 0, res.Error
	}
	return res.RowsAffected, nil
}
