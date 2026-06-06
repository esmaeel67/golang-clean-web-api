package middlewares

import (
	"fmt"
	"net/http"

	"github.com/esmaeel67/golang-clean-web-api/api/helper"
	"github.com/gin-gonic/gin"
)

func ErrorHandler(c *gin.Context, err any) {
	if e, ok := err.(error); ok {
		httpResponse := helper.GenerateBaseResponseWithError(nil, false, helper.CustomRecovery, e)
		c.AbortWithStatusJSON(http.StatusInternalServerError, httpResponse)
		return
	}

	httpResponse := helper.GenerateBaseResponseWithError(nil, false, helper.CustomRecovery, fmt.Errorf("%v", err))
	c.AbortWithStatusJSON(http.StatusInternalServerError, httpResponse)
}
