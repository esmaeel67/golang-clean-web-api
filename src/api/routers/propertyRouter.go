package routers

import (
	"github.com/esmaeel67/golang-clean-web-api/api/handlers"
	"github.com/esmaeel67/golang-clean-web-api/config"
	"github.com/gin-gonic/gin"
)

func PropertyCategoryRouter(router *gin.RouterGroup, cfg *config.Config) {
	handler := handlers.NewPropertyCategoryHandler(cfg)
	router.POST("/:id", handler.Create)
	router.PUT("/:id", handler.Update)
	router.DELETE("/:id", handler.Delete)
	router.GET("/:id", handler.GetById)
	router.POST("/get-by-filter", handler.GetByFilter)
}

func PropertyRouter(router *gin.RouterGroup, cfg *config.Config) {
	handler := handlers.NewPropertyHandler(cfg)
	router.POST("/", handler.Create)
	router.PUT("/:id", handler.Update)
	router.DELETE("/:id", handler.Delete)
	router.GET("/:id", handler.GetById)
	router.POST("/get-by-filter", handler.GetByFilter)
}
