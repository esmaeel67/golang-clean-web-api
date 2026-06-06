package routers

import (
	"github.com/esmaeel67/golang-clean-web-api/api/handlers"
	"github.com/esmaeel67/golang-clean-web-api/config"
	"github.com/gin-gonic/gin"
)

func FilesRouter(router *gin.RouterGroup, cfg *config.Config) {

	handler := handlers.NewFilesHandler(cfg)

	router.POST("/", handler.Create)
	router.PUT("/:id", handler.Update)
	router.DELETE("/:id", handler.Delete)
	router.GET("/:id", handler.GetById)

}
