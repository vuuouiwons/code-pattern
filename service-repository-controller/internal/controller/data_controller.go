package controller

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"service-repository-controller/internal/dto"
	"service-repository-controller/internal/service"
	"service-repository-controller/pkg/response"
)

// DataController handles HTTP requests for Data CRUD endpoints.
type DataController interface {
	BulkCreate(c *gin.Context)
	GetAll(c *gin.Context)
	GetByID(c *gin.Context)
	BulkUpdate(c *gin.Context)
	BulkDelete(c *gin.Context)
}

type dataController struct {
	dataService service.DataService
}

// NewDataController creates a DataController backed by a DataService.
func NewDataController(dataService service.DataService) DataController {
	return &dataController{dataService: dataService}
}

func (ctrl *dataController) BulkCreate(c *gin.Context) {
	var req []dto.CreateDataRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request payload; expected a JSON array of items", formatValidationErrors(err))
		return
	}

	if err := binding.Validator.ValidateStruct(dto.BulkCreateDataValidation{Items: req}); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Validation failed", formatValidationErrors(err))
		return
	}

	created, err := ctrl.dataService.BulkCreate(c.Request.Context(), req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create data records", nil)
		return
	}

	response.Success(c, http.StatusCreated, "Data records created successfully", created)
}

func (ctrl *dataController) GetAll(c *gin.Context) {
	items, err := ctrl.dataService.GetAll(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve data records", nil)
		return
	}

	response.Success(c, http.StatusOK, "Data records retrieved successfully", items)
}

func (ctrl *dataController) GetByID(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_ID", "Path parameter 'id' must be a positive integer", nil)
		return
	}

	item, err := ctrl.dataService.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrDataNotFound) {
			response.Error(c, http.StatusNotFound, "NOT_FOUND", "Data record not found", nil)
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve data record", nil)
		return
	}

	response.Success(c, http.StatusOK, "Data record retrieved successfully", item)
}

func (ctrl *dataController) BulkUpdate(c *gin.Context) {
	var req []dto.UpdateDataRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request payload; expected a JSON array of update objects", formatValidationErrors(err))
		return
	}

	if err := binding.Validator.ValidateStruct(dto.BulkUpdateDataValidation{Items: req}); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Validation failed", formatValidationErrors(err))
		return
	}

	updated, err := ctrl.dataService.BulkUpdate(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrDataNotFound) {
			response.Error(c, http.StatusNotFound, "NOT_FOUND", "One or more target data records do not exist; transaction rolled back", nil)
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update data records", nil)
		return
	}

	response.Success(c, http.StatusOK, "Data records updated successfully", updated)
}

func (ctrl *dataController) BulkDelete(c *gin.Context) {
	var req dto.BulkDeleteDataRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid delete payload", formatValidationErrors(err))
		return
	}

	res, err := ctrl.dataService.BulkDelete(c.Request.Context(), req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to delete data records", nil)
		return
	}

	response.Success(c, http.StatusOK, "Data records deleted successfully", res)
}

func parseUintParam(c *gin.Context, name string) (uint, error) {
	raw := c.Param(name)
	val, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || val == 0 {
		return 0, errors.New("invalid uint param")
	}
	return uint(val), nil
}
