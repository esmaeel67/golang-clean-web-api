package middlewares

import (
	"net/http"

	"github.com/didip/tollbooth/v8"
	"github.com/esmaeel67/golang-clean-web-api/api/helper"
	"github.com/gin-gonic/gin"
)

func LimitByRequest() gin.HandlerFunc {
	lmt := tollbooth.NewLimiter(11, nil)

	return func(ctx *gin.Context) {
		err := tollbooth.LimitByRequest(lmt, ctx.Writer, ctx.Request)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusTooManyRequests,
				helper.GenerateBaseResponseWithError(nil, false, helper.LimiterError, err))
			return
		}

		ctx.Next()
	}

}
