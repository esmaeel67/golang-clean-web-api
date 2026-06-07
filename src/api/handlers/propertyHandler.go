package handlers

import (
	"net/http"

	"github.com/esmaeel67/golang-clean-web-api/api/dto"
	"github.com/esmaeel67/golang-clean-web-api/api/helper"
	"github.com/esmaeel67/golang-clean-web-api/config"
	"github.com/esmaeel67/golang-clean-web-api/services"
	"github.com/gin-gonic/gin"
)

type PropertyHandler struct {
	propertyService *services.PropertyService
}

func NewPropertyHandler(cfg *config.Config) *PropertyHandler {
	return &PropertyHandler{
		propertyService: services.NewPropertyService(cfg),
	}
}

// CreateProperty godoc
// @Summary Create a new Property
// @Description Create a new Property
// @Tags Property
// @Accept json
// @Produce json
// @Param Request body dto.CreatePropertyRequest true "CreatePropertyRequest"
// @Success 201 {object} helper.BaseHttpResponse
// @Failure 400 {object} helper.BaseHttpResponse
// @Failure 409 {object} helper.BaseHttpResponse
// @Failure 500 {object} helper.BaseHttpResponse
// @Router /v1/properties [post]
// @Security AuthBearer
func (h *PropertyHandler) Create(ctx *gin.Context) {
	Create(ctx, h.propertyService.Create)
}

// update
// UpdateProperty godoc
// @Summary Update a new Property
// @Description Update an existing Property
// @Tags Property
// @Accept json
// @Produces json
// @Param id path int true "Property Id"
// @Param Request body dto.UpdatePropertyRequest true "Update Property request"
// @Success 200 {object} helper.BaseHttpResponse "Property updated successfully"
// @Failure 404 {object} helper.BaseHttpResponse "Bad request"
// @Router /v1/properties/{id} [put]
// @Security AuthBearer
func (h *PropertyHandler) Update(ctx *gin.Context) {
	// id, _ := strconv.Atoi(ctx.Params.ByName("id"))
	Update(ctx, h.propertyService.Update)
}

// Delete
// DeleteProperty godoc
// @Summary Delete a Property
// @Description Delete a Property by ID
// @Tags Property
// @Accept json
// @Produces json
// @Param id path int true "Property Id"
// @Success 200 {object} helper.BaseHttpResponse "Property deleted successfully"
// @Failure 404 {object} helper.BaseHttpResponse "Bad request"
// @Router /v1/properties/{id} [delete]
// @Security AuthBearer
func (h *PropertyHandler) Delete(ctx *gin.Context) {
	Delete(ctx, h.propertyService.Delete)
}

// GetById godoc
// @Summary get Property by id
// @Description get Property by id
// @Tags Property
// @Accept json
// @Produce json
// @Param id path int true "Property id"
// @Success 200 {object} helper.BaseHttpResponse
// @Failure 400 {object} helper.BaseHttpResponse
// @Failure 404 {object} helper.BaseHttpResponse
// @Router /v1/properties/{id} [get]
// @Security AuthBearer
func (h *PropertyHandler) GetById(ctx *gin.Context) {
	GetById(ctx, h.propertyService.GetById)
}

// Get by filter
// GetProperty godoc
// @Summary get Property by filter
// @Description get Property by filter
// @Tags Property
// @Accept json
// @Produce json
// @Param Request body dto.PaginationInputWithFilter true "request"
// @Success 200 {object} helper.BaseHttpResponse{result=dto.PagedList[dto.PropertyResponse]} "Property response"
// @Failure 400 {object} helper.BaseHttpResponse
// @Failure 404 {object} helper.BaseHttpResponse
// @Router /v1/properties/get-by-filter [Post]
// @Security AuthBearer
func (h *PropertyHandler) GetByFilter(c *gin.Context) {

	req := dto.PaginationInputWithFilter{}
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, helper.GenerateBaseResponseWithValidationError(nil, false, -1, err))
		return
	}

	res, err := h.propertyService.GetByFilter(c, &req)
	if err != nil {
		c.AbortWithStatusJSON(helper.TranslateErrorToStatusCode(err), helper.GenerateBaseResponseWithError(nil, false, -1, err))
		return
	}
	c.JSON(http.StatusOK, helper.GenerateBaseResponse(res, true, 0))
}
