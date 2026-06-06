package handlers

import (
	"net/http"

	"github.com/esmaeel67/golang-clean-web-api/api/dto"
	"github.com/esmaeel67/golang-clean-web-api/api/helper"
	"github.com/esmaeel67/golang-clean-web-api/config"
	"github.com/esmaeel67/golang-clean-web-api/services"
	"github.com/gin-gonic/gin"
)

type CityHandler struct {
	cityService *services.CityService
}

func NewCityHandler(cfg *config.Config) *CityHandler {
	return &CityHandler{
		cityService: services.NewCityService(cfg),
	}
}

// CreateCity godoc
// @Summary Create a new City
// @Description Create a new City
// @Tags Cities
// @Accept json
// @Produce json
// @Param Request body dto.CreateUpdateCityRequest true "CreateUpdateCityRequest"
// @Success 201 {object} helper.BaseHttpResponse
// @Failure 400 {object} helper.BaseHttpResponse
// @Failure 409 {object} helper.BaseHttpResponse
// @Failure 500 {object} helper.BaseHttpResponse
// @Router /v1/cities [post]
// @Security AuthBearer
func (h *CityHandler) Create(ctx *gin.Context) {
	Create(ctx, h.cityService.Create)
	// req := new(dto.CreateUpdateCityRequest)
	// err := ctx.ShouldBindJSON(req)

	// if err != nil {
	// 	ctx.AbortWithStatusJSON(http.StatusBadRequest, helper.GenerateBaseResponseWithValidationError(nil, false, 121, err))
	// 	return
	// }

	// res, err := h.cityService.Create(ctx, req)
	// if err != nil {
	// 	ctx.AbortWithStatusJSON(helper.TranslateErrorToStatusCode(err), helper.GenerateBaseResponseWithError(nil, false, 121, err))
	// 	return
	// }
	// ctx.JSON(http.StatusCreated, helper.GenerateBaseResponse(res, true, 0))
}

// update
// UpdateCity godoc
// @Summary Update a new City
// @Description Update an existing City
// @Tags Cities
// @Accept json
// @Produces json
// @Param id path int true "City Id"
// @Param Request body dto.CreateUpdateCityRequest true "Update City request"
// @Success 200 {object} helper.BaseHttpResponse "City updated successfully"
// @Failure 404 {object} helper.BaseHttpResponse "Bad request"
// @Router /v1/cities/{id} [put]
// @Security AuthBearer
func (h *CityHandler) Update(ctx *gin.Context) {
	// id, _ := strconv.Atoi(ctx.Params.ByName("id"))
	Update(ctx, h.cityService.Update)

	// req := new(dto.CreateUpdateCityRequest)
	// err := ctx.ShouldBindJSON(&req)
	// if err != nil {
	// 	ctx.AbortWithStatusJSON(http.StatusBadRequest, helper.GenerateBaseResponseWithValidationError(nil, false, -1, err))
	// 	return
	// }

	// res, err := h.cityService.Update(ctx, id, req)
	// if err != nil {
	// 	ctx.AbortWithStatusJSON(helper.TranslateErrorToStatusCode(err), helper.GenerateBaseResponseWithError(nil, false, -1, err))
	// 	return
	// }

	// ctx.JSON(http.StatusOK, helper.GenerateBaseResponse(res, true, 0))
}

// Delete
// DeleteCity godoc
// @Summary Delete a City
// @Description Delete a City by ID
// @Tags Cities
// @Accept json
// @Produces json
// @Param id path int true "City Id"
// @Success 200 {object} helper.BaseHttpResponse "City deleted successfully"
// @Failure 404 {object} helper.BaseHttpResponse "Bad request"
// @Router /v1/cities/{id} [delete]
// @Security AuthBearer
func (h *CityHandler) Delete(ctx *gin.Context) {
	Delete(ctx, h.cityService.Delete)
	// id, _ := strconv.Atoi(ctx.Params.ByName("id"))

	// if id == 0 {
	// 	ctx.AbortWithStatusJSON(http.StatusBadRequest, helper.GenerateBaseResponse(nil, false, -1))
	// 	return
	// }

	// err := h.cityService.Delete(ctx, id)

	// if err != nil {
	// 	ctx.AbortWithStatusJSON(helper.TranslateErrorToStatusCode(err), helper.GenerateBaseResponseWithError(nil, false, -1, err))
	// 	return
	// }

	// ctx.JSON(http.StatusAccepted, helper.GenerateBaseResponse(nil, true, 0))
}

// GetById godoc
// @Summary get City by id
// @Description get City by id
// @Tags Cities
// @Accept json
// @Produce json
// @Param id path int true "City id"
// @Success 200 {object} helper.BaseHttpResponse
// @Failure 400 {object} helper.BaseHttpResponse
// @Failure 404 {object} helper.BaseHttpResponse
// @Router /v1/cities/{id} [get]
// @Security AuthBearer
func (h *CityHandler) GetById(ctx *gin.Context) {
	GetById(ctx, h.cityService.GetById)
	// id, _ := strconv.Atoi(ctx.Params.ByName("id"))
	// if id == 0 {
	// 	ctx.AbortWithStatusJSON(http.StatusBadRequest, helper.GenerateBaseResponse(nil, false, -1))
	// 	return
	// }
	// dto, err := h.cityService.GetById(ctx, id)
	// if err != nil {
	// 	ctx.AbortWithStatusJSON(helper.TranslateErrorToStatusCode(err), helper.GenerateBaseResponseWithError(nil, false, -1, err))
	// 	return
	// }
	// ctx.JSON(http.StatusOK, helper.GenerateBaseResponse(dto, true, 0))
}

// Get by filter
// GetCities godoc
// @Summary get Cities by filter
// @Description get Cities by filter
// @Tags Cities
// @Accept json
// @Produce json
// @Param Request body dto.PaginationInputWithFilter true "request"
// @Success 200 {object} helper.BaseHttpResponse{result=dto.PagedList[dto.CityResponse]} "City response"
// @Failure 400 {object} helper.BaseHttpResponse
// @Failure 404 {object} helper.BaseHttpResponse
// @Router /v1/cities/get-by-filter [Post]
// @Security AuthBearer
func (h *CityHandler) GetByFilter(c *gin.Context) {

	req := dto.PaginationInputWithFilter{}
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, helper.GenerateBaseResponseWithValidationError(nil, false, -1, err))
		return
	}

	res, err := h.cityService.GetByFilter(c, &req)
	if err != nil {
		c.AbortWithStatusJSON(helper.TranslateErrorToStatusCode(err), helper.GenerateBaseResponseWithError(nil, false, -1, err))
		return
	}
	c.JSON(http.StatusOK, helper.GenerateBaseResponse(res, true, 0))
}
