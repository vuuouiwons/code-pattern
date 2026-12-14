package dto

import "service-repository-controller/internal/model"

// CreateDataRequest represents a single item in a bulk create request.
type CreateDataRequest struct {
	Data1 string `json:"data1" binding:"required"`
	Data2 string `json:"data2"`
	Data3 string `json:"data3"`
}

// BulkCreateDataValidation wraps the slice so Gin's validator enforces required,min=1,dive.
type BulkCreateDataValidation struct {
	Items []CreateDataRequest `binding:"required,min=1,dive"`
}

// UpdateDataRequest represents a single item in a bulk update request.
type UpdateDataRequest struct {
	ID    uint   `json:"id" binding:"required"`
	Data1 string `json:"data1"`
	Data2 string `json:"data2"`
	Data3 string `json:"data3"`
}

// BulkUpdateDataValidation wraps the slice so Gin's validator enforces required,min=1,dive.
type BulkUpdateDataValidation struct {
	Items []UpdateDataRequest `binding:"required,min=1,dive"`
}

// BulkDeleteDataRequest is the payload for DELETE /api/v1/data.
type BulkDeleteDataRequest struct {
	IDs []uint `json:"ids" binding:"required,min=1,dive,gt=0"`
}

// BulkDeleteDataResponse is returned after bulk deleting Data records.
type BulkDeleteDataResponse struct {
	DeletedCount int64 `json:"deleted_count"`
}

// DataResponse is the HTTP response representation of a Data record.
type DataResponse struct {
	ID    uint   `json:"id"`
	Data1 string `json:"data1"`
	Data2 string `json:"data2"`
	Data3 string `json:"data3"`
}

// NewDataResponse maps a single Data model to a DataResponse DTO.
func NewDataResponse(d model.Data) DataResponse {
	return DataResponse{
		ID:    d.ID,
		Data1: d.Data1,
		Data2: d.Data2,
		Data3: d.Data3,
	}
}

// NewDataResponseList maps a slice of Data models to a slice of DataResponse DTOs.
func NewDataResponseList(items []model.Data) []DataResponse {
	res := make([]DataResponse, len(items))
	for i, item := range items {
		res[i] = NewDataResponse(item)
	}
	return res
}
