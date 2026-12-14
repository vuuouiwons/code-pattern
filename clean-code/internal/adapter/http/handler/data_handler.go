package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"clean-code/internal/adapter/http/dto"
	"clean-code/internal/adapter/http/response"
	"clean-code/internal/domain"
)

// DataHandler handles HTTP CRUD requests for Data by delegating to domain.DataUseCase.
type DataHandler struct {
	dataUseCase domain.DataUseCase
}

// NewDataHandler constructs a new DataHandler.
func NewDataHandler(dataUseCase domain.DataUseCase) *DataHandler {
	return &DataHandler{dataUseCase: dataUseCase}
}

type bulkCreateValidationWrapper struct {
	Items []dto.CreateDataRequest `binding:"required,min=1,dive"`
}

type bulkUpdateValidationWrapper struct {
	Items []dto.UpdateDataRequest `binding:"required,min=1,dive"`
}

// BulkCreate handles POST /api/v1/data.
func (h *DataHandler) BulkCreate(c *gin.Context) {
	var req []dto.CreateDataRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	if err := binding.Validator.ValidateStruct(bulkCreateValidationWrapper{Items: req}); err != nil {
		response.ValidationError(c, err)
		return
	}

	created, err := h.dataUseCase.BulkCreate(c.Request.Context(), dto.ToDomainDataFromCreate(req))
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, dto.ToDataResponseList(created))
}

// GetAll handles GET /api/v1/data.
func (h *DataHandler) GetAll(c *gin.Context) {
	items, err := h.dataUseCase.GetAll(c.Request.Context())
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, dto.ToDataResponseList(items))
}

// GetByID handles GET /api/v1/data/:id.
func (h *DataHandler) GetByID(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid id parameter", err.Error())
		return
	}

	item, err := h.dataUseCase.GetByID(c.Request.Context(), id)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, dto.ToDataResponse(*item))
}

// BulkUpdate handles PUT /api/v1/data.
func (h *DataHandler) BulkUpdate(c *gin.Context) {
	var req []dto.UpdateDataRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	if err := binding.Validator.ValidateStruct(bulkUpdateValidationWrapper{Items: req}); err != nil {
		response.ValidationError(c, err)
		return
	}

	updated, err := h.dataUseCase.BulkUpdate(c.Request.Context(), dto.ToDomainDataFromUpdate(req))
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, dto.ToDataResponseList(updated))
}

// BulkDelete handles DELETE /api/v1/data.
func (h *DataHandler) BulkDelete(c *gin.Context) {
	var req dto.DeleteDataRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	deletedCount, err := h.dataUseCase.BulkDelete(c.Request.Context(), req.IDs)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, dto.BulkDeleteResponse{
		DeletedCount: deletedCount,
	})
}

func parseUintParam(c *gin.Context, name string) (uint, error) {
	raw := c.Param(name)
	parsed, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(parsed), nil
}
