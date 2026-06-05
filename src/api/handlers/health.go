package handlers

import (
	"net/http"

	"github.com/esmaeel67/golang-clean-web-api/api/helper"
	"github.com/esmaeel67/golang-clean-web-api/api/validations"
	"github.com/gin-gonic/gin"
)

type (
	GenerateBaseResponse = helper.BaseHttpResponse
	ValidationError      = validations.ValidationError
)

type HealthHandler struct {
}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// HealthCheck godoc
// @Summery Health godoc
// @Description Health check
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} GenerateBaseResponse "Success"
// @Failure 400 {object} GenerateBaseResponse "Failed"
// @Router /v1/health/ [get]
func (handler *HealthHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, helper.GenerateBaseResponse("Working!", true, 0))
}
