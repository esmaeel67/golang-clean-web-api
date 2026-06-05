package handlers

import (
	"net/http"
	"strconv"

	"github.com/esmaeel67/golang-clean-web-api/api/dto"
	"github.com/esmaeel67/golang-clean-web-api/api/helper"
	"github.com/esmaeel67/golang-clean-web-api/config"
	"github.com/esmaeel67/golang-clean-web-api/services"
	"github.com/gin-gonic/gin"
)

type CountryHandler struct {
	countryService *services.CountryService
}

func NewCountryHandler(cfg *config.Config) *CountryHandler {
	return &CountryHandler{
		countryService: services.NewCountryService(cfg),
	}
}

// CreateCountry godoc
// @Summary Create a new country
// @Description Create a new country
// @Tags Countries
// @Accept json
// @Produce json
// @Param Request body dto.CreateUpdateCountryRequest true "CreateUpdateCountryRequest"
// @Success 201 {object} helper.BaseHttpResponse
// @Failure 400 {object} helper.BaseHttpResponse
// @Failure 409 {object} helper.BaseHttpResponse
// @Failure 500 {object} helper.BaseHttpResponse
// @Router /v1/countries [post]
// @Security AuthBearer
func (h *CountryHandler) Create(ctx *gin.Context) {
	req := new(dto.CreateUpdateCountryRequest)
	err := ctx.ShouldBindJSON(req)

	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, helper.GenerateBaseResponseWithValidationError(nil, false, 121, err))
		return
	}

	res, err := h.countryService.Create(ctx, req)
	if err != nil {
		ctx.AbortWithStatusJSON(helper.TranslateErrorToStatusCode(err), helper.GenerateBaseResponseWithError(nil, false, 121, err))
		return
	}
	ctx.JSON(http.StatusCreated, helper.GenerateBaseResponse(res, true, 0))
}

// update
// UpdateCountry godoc
// @Summary Update a new country
// @Description Update an existing country
// @Tags Countries
// @Accept json
// @Produces json
// @Param id path int true "country Id"
// @Param Request body dto.CreateUpdateCountryRequest true "Update country request"
// @Success 200 {object} helper.BaseHttpResponse "Country updated successfully"
// @Failure 404 {object} helper.BaseHttpResponse "Bad request"
// @Router /v1/countries/{id} [put]
// @Security AuthBearer
func (h *CountryHandler) Update(ctx *gin.Context) {
	id, _ := strconv.Atoi(ctx.Params.ByName("id"))

	req := new(dto.CreateUpdateCountryRequest)
	err := ctx.ShouldBindJSON(&req)
	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, helper.GenerateBaseResponseWithValidationError(nil, false, -1, err))
		return
	}

	res, err := h.countryService.Update(ctx, id, req)
	if err != nil {
		ctx.AbortWithStatusJSON(helper.TranslateErrorToStatusCode(err), helper.GenerateBaseResponseWithError(nil, false, -1, err))
		return
	}

	ctx.JSON(http.StatusOK, helper.GenerateBaseResponse(res, true, 0))
}

// Delete
// DeleteCountry godoc
// @Summary Delete a country
// @Description Delete a country by ID
// @Tags Countries
// @Accept json
// @Produces json
// @Param id path int true "country Id"
// @Success 200 {object} helper.BaseHttpResponse "Country deleted successfully"
// @Failure 404 {object} helper.BaseHttpResponse "Bad request"
// @Router /v1/countries/{id} [delete]
// @Security AuthBearer
func (h *CountryHandler) Delete(ctx *gin.Context) {
	id, _ := strconv.Atoi(ctx.Params.ByName("id"))

	if id == 0 {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, helper.GenerateBaseResponse(nil, false, -1))
		return
	}

	err := h.countryService.Delete(ctx, id)

	if err != nil {
		ctx.AbortWithStatusJSON(helper.TranslateErrorToStatusCode(err), helper.GenerateBaseResponseWithError(nil, false, -1, err))
		return
	}

	ctx.JSON(http.StatusAccepted, helper.GenerateBaseResponse(nil, true, 0))
}

// GetById godoc
// @Summary get country by id
// @Description get country by id
// @Tags Countries
// @Accept json
// @Produce json
// @Param id path int true "country id"
// @Success 200 {object} helper.BaseHttpResponse
// @Failure 400 {object} helper.BaseHttpResponse
// @Failure 404 {object} helper.BaseHttpResponse
// @Router /v1/countries/{id} [get]
// @Security AuthBearer
func (h *CountryHandler) GetById(ctx *gin.Context) {
	id, _ := strconv.Atoi(ctx.Params.ByName("id"))
	if id == 0 {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, helper.GenerateBaseResponse(nil, false, -1))
		return
	}
	dto, err := h.countryService.GetById(ctx, id)
	if err != nil {
		ctx.AbortWithStatusJSON(helper.TranslateErrorToStatusCode(err), helper.GenerateBaseResponseWithError(nil, false, -1, err))
		return
	}
	ctx.JSON(http.StatusOK, helper.GenerateBaseResponse(dto, true, 0))
}

// Get by filter
// GetCountries godoc
// @Summary get countries by filter
// @Description get countries by filter
// @Tags Countries
// @Accept json
// @Produce json
// @Param Request body dto.PaginationInputWithFilter true "request"
// @Success 200 {object} helper.BaseHttpResponse{result=dto.PagedList[dto.CountryResponse]} "Country response"
// @Failure 400 {object} helper.BaseHttpResponse
// @Failure 404 {object} helper.BaseHttpResponse
// @Router /v1/countries/get-by-filter [Post]
// @Security AuthBearer
func (h *CountryHandler) GetByFilter(c *gin.Context) {

	req := dto.PaginationInputWithFilter{}
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, helper.GenerateBaseResponseWithValidationError(nil, false, -1, err))
		return
	}

	res, err := h.countryService.GetByFilter(c, &req)
	if err != nil {
		c.AbortWithStatusJSON(helper.TranslateErrorToStatusCode(err), helper.GenerateBaseResponseWithError(nil, false, -1, err))
		return
	}
	c.JSON(http.StatusOK, helper.GenerateBaseResponse(res, true, 0))
}
