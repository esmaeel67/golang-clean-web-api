package handlers

import (
	"net/http"

	"github.com/esmaeel67/golang-clean-web-api/api/dto"
	"github.com/esmaeel67/golang-clean-web-api/api/helper"
	"github.com/esmaeel67/golang-clean-web-api/config"
	"github.com/esmaeel67/golang-clean-web-api/services"
	"github.com/gin-gonic/gin"
)

type PropertyCategoryHandler struct {
	propertyCategoryService *services.PropertyCategoryService
}

func NewPropertyCategoryHandler(cfg *config.Config) *PropertyCategoryHandler {
	return &PropertyCategoryHandler{
		propertyCategoryService: services.NewPropertyCategoryService(cfg),
	}
}

// CreatePropertyCategory godoc
// @Summary Create a new PropertyCategory
// @Description Create a new PropertyCategory
// @Tags Property category
// @Accept json
// @Produce json
// @Param Request body dto.CreatePropertyCategoryRequest true "CreatePropertyCategoryRequest"
// @Success 201 {object} helper.BaseHttpResponse
// @Failure 400 {object} helper.BaseHttpResponse
// @Failure 409 {object} helper.BaseHttpResponse
// @Failure 500 {object} helper.BaseHttpResponse
// @Router /v1/property-categories [post]
// @Security AuthBearer
func (h *PropertyCategoryHandler) Create(ctx *gin.Context) {
	Create(ctx, h.propertyCategoryService.Create)
}

// update
// UpdatePropertyCategory godoc
// @Summary Update a new PropertyCategory
// @Description Update an existing PropertyCategory
// @Tags Property category
// @Accept json
// @Produces json
// @Param id path int true "PropertyCategory Id"
// @Param Request body dto.UpdatePropertyCategoryRequest true "Update PropertyCategory request"
// @Success 200 {object} helper.BaseHttpResponse "PropertyCategory updated successfully"
// @Failure 404 {object} helper.BaseHttpResponse "Bad request"
// @Router /v1/property-categories/{id} [put]
// @Security AuthBearer
func (h *PropertyCategoryHandler) Update(ctx *gin.Context) {
	// id, _ := strconv.Atoi(ctx.Params.ByName("id"))
	Update(ctx, h.propertyCategoryService.Update)
}

// Delete
// DeletePropertyCategory godoc
// @Summary Delete a PropertyCategory
// @Description Delete a PropertyCategory by ID
// @Tags Property category
// @Accept json
// @Produces json
// @Param id path int true "PropertyCategory Id"
// @Success 200 {object} helper.BaseHttpResponse "PropertyCategory deleted successfully"
// @Failure 404 {object} helper.BaseHttpResponse "Bad request"
// @Router /v1/property-categories/{id} [delete]
// @Security AuthBearer
func (h *PropertyCategoryHandler) Delete(ctx *gin.Context) {
	Delete(ctx, h.propertyCategoryService.Delete)
}

// GetById godoc
// @Summary get PropertyCategory by id
// @Description get PropertyCategory by id
// @Tags Property category
// @Accept json
// @Produce json
// @Param id path int true "PropertyCategory id"
// @Success 200 {object} helper.BaseHttpResponse
// @Failure 400 {object} helper.BaseHttpResponse
// @Failure 404 {object} helper.BaseHttpResponse
// @Router /v1/property-categories/{id} [get]
// @Security AuthBearer
func (h *PropertyCategoryHandler) GetById(ctx *gin.Context) {
	GetById(ctx, h.propertyCategoryService.GetById)
}

// Get by filter
// GetPropertyCategories godoc
// @Summary get PropertyCategories by filter
// @Description get PropertyCategories by filter
// @Tags Property category
// @Accept json
// @Produce json
// @Param Request body dto.PaginationInputWithFilter true "request"
// @Success 200 {object} helper.BaseHttpResponse{result=dto.PagedList[dto.PropertyCategoryResponse]} "PropertyCategory response"
// @Failure 400 {object} helper.BaseHttpResponse
// @Failure 404 {object} helper.BaseHttpResponse
// @Router /v1/property-categories/get-by-filter [Post]
// @Security AuthBearer
func (h *PropertyCategoryHandler) GetByFilter(c *gin.Context) {

	req := dto.PaginationInputWithFilter{}
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, helper.GenerateBaseResponseWithValidationError(nil, false, -1, err))
		return
	}

	res, err := h.propertyCategoryService.GetByFilter(c, &req)
	if err != nil {
		c.AbortWithStatusJSON(helper.TranslateErrorToStatusCode(err), helper.GenerateBaseResponseWithError(nil, false, -1, err))
		return
	}
	c.JSON(http.StatusOK, helper.GenerateBaseResponse(res, true, 0))
}
