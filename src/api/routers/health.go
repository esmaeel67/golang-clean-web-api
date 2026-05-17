package routers

import (
	"github.com/esmaeel67/golang-clean-web-api/api/handlers"
	"github.com/gin-gonic/gin"
)

func Health(r *gin.RouterGroup) {
	handler := handlers.NewHealthHandler()
	// r.GET("/", middlewares.TestMiddleware(), handler.Health)
	r.GET("/", handler.Health)

}
