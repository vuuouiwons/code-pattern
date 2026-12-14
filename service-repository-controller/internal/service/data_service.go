package service

import (
	"context"
	"errors"

	"service-repository-controller/internal/dto"
	"service-repository-controller/internal/model"
	"service-repository-controller/internal/repository"
)

// DataService defines business operations for Data resources.
type DataService interface {
	BulkCreate(ctx context.Context, req []dto.CreateDataRequest) ([]dto.DataResponse, error)
	GetAll(ctx context.Context) ([]dto.DataResponse, error)
	GetByID(ctx context.Context, id uint) (*dto.DataResponse, error)
	BulkUpdate(ctx context.Context, req []dto.UpdateDataRequest) ([]dto.DataResponse, error)
	BulkDelete(ctx context.Context, req dto.BulkDeleteDataRequest) (*dto.BulkDeleteDataResponse, error)
}

type dataService struct {
	dataRepo repository.DataRepository
}

// NewDataService creates a new DataService backed by a DataRepository.
func NewDataService(dataRepo repository.DataRepository) DataService {
	return &dataService{dataRepo: dataRepo}
}

func (s *dataService) BulkCreate(ctx context.Context, req []dto.CreateDataRequest) ([]dto.DataResponse, error) {
	records := make([]model.Data, len(req))
	for i, item := range req {
		records[i] = model.Data{
			Data1: item.Data1,
			Data2: item.Data2,
			Data3: item.Data3,
		}
	}

	created, err := s.dataRepo.BulkCreate(ctx, records)
	if err != nil {
		return nil, err
	}

	return dto.NewDataResponseList(created), nil
}

func (s *dataService) GetAll(ctx context.Context) ([]dto.DataResponse, error) {
	records, err := s.dataRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	return dto.NewDataResponseList(records), nil
}

func (s *dataService) GetByID(ctx context.Context, id uint) (*dto.DataResponse, error) {
	record, err := s.dataRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrDataNotFound
		}
		return nil, err
	}

	res := dto.NewDataResponse(*record)
	return &res, nil
}

func (s *dataService) BulkUpdate(ctx context.Context, req []dto.UpdateDataRequest) ([]dto.DataResponse, error) {
	records := make([]model.Data, len(req))
	for i, item := range req {
		records[i] = model.Data{
			ID:    item.ID,
			Data1: item.Data1,
			Data2: item.Data2,
			Data3: item.Data3,
		}
	}

	updated, err := s.dataRepo.BulkUpdate(ctx, records)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrDataNotFound
		}
		return nil, err
	}

	return dto.NewDataResponseList(updated), nil
}

func (s *dataService) BulkDelete(ctx context.Context, req dto.BulkDeleteDataRequest) (*dto.BulkDeleteDataResponse, error) {
	deletedCount, err := s.dataRepo.BulkDelete(ctx, req.IDs)
	if err != nil {
		return nil, err
	}

	return &dto.BulkDeleteDataResponse{
		DeletedCount: deletedCount,
	}, nil
}
