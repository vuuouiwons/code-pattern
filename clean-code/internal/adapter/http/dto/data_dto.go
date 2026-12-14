package dto

import "clean-code/internal/domain"

// CreateDataRequest represents a single item in a bulk create request.
type CreateDataRequest struct {
	Data1 string `json:"data1"`
	Data2 string `json:"data2"`
	Data3 string `json:"data3"`
}

// UpdateDataRequest represents a single item in a bulk update request.
type UpdateDataRequest struct {
	ID    uint   `json:"id" binding:"required"`
	Data1 string `json:"data1"`
	Data2 string `json:"data2"`
	Data3 string `json:"data3"`
}

// DeleteDataRequest represents the payload for bulk deleting Data records by IDs.
type DeleteDataRequest struct {
	IDs []uint `json:"ids" binding:"required,min=1,dive,gt=0"`
}

// DataResponse represents a Data entity serialized for HTTP responses.
type DataResponse struct {
	ID    uint   `json:"id"`
	Data1 string `json:"data1"`
	Data2 string `json:"data2"`
	Data3 string `json:"data3"`
}

// BulkDeleteResponse reports the number of records removed in a bulk delete operation.
type BulkDeleteResponse struct {
	DeletedCount int64 `json:"deleted_count"`
}

// ToDomainDataFromCreate maps []CreateDataRequest DTOs to []domain.Data entities.
func ToDomainDataFromCreate(reqs []CreateDataRequest) []domain.Data {
	items := make([]domain.Data, len(reqs))
	for i, req := range reqs {
		items[i] = domain.Data{
			Data1: req.Data1,
			Data2: req.Data2,
			Data3: req.Data3,
		}
	}
	return items
}

// ToDomainDataFromUpdate maps []UpdateDataRequest DTOs to []domain.Data entities.
func ToDomainDataFromUpdate(reqs []UpdateDataRequest) []domain.Data {
	items := make([]domain.Data, len(reqs))
	for i, req := range reqs {
		items[i] = domain.Data{
			ID:    req.ID,
			Data1: req.Data1,
			Data2: req.Data2,
			Data3: req.Data3,
		}
	}
	return items
}

// ToDataResponse maps a domain.Data entity to a DataResponse DTO.
func ToDataResponse(item domain.Data) DataResponse {
	return DataResponse{
		ID:    item.ID,
		Data1: item.Data1,
		Data2: item.Data2,
		Data3: item.Data3,
	}
}

// ToDataResponseList maps a slice of domain.Data entities to []DataResponse DTOs.
func ToDataResponseList(items []domain.Data) []DataResponse {
	res := make([]DataResponse, len(items))
	for i, item := range items {
		res[i] = ToDataResponse(item)
	}
	return res
}
