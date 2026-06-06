package api

import (
	"fmt"

	"github.com/esmaeel67/golang-clean-web-api/api/helper"
	_ "github.com/esmaeel67/golang-clean-web-api/api/helper"
	"github.com/esmaeel67/golang-clean-web-api/constants"

	"github.com/esmaeel67/golang-clean-web-api/api/middlewares"
	"github.com/esmaeel67/golang-clean-web-api/api/routers"
	"github.com/esmaeel67/golang-clean-web-api/api/validations"
	"github.com/esmaeel67/golang-clean-web-api/config"
	"github.com/esmaeel67/golang-clean-web-api/docs"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger" // Provides WrapHandler
)

type (
	GenerateBaseResponse = helper.BaseHttpResponse
	ValidationError      = validations.ValidationError
)

func InitServer(cfg *config.Config) {
	r := gin.New()
	RegisterValidation()
	r.Use(middlewares.Cors(cfg))

	r.Use(middlewares.DefaultStructuredLogger(cfg))
	r.Use(gin.Logger(), gin.CustomRecovery(middlewares.ErrorHandler), middlewares.LimitByRequest() /*middlewares.TestMiddleware()*/)

	RegisterRoutes(r, cfg)
	RegisterSwagger(r, cfg)
	r.Run(fmt.Sprintf(":%s", cfg.Server.Port))

}

func RegisterValidation() {

	val, ok := binding.Validator.Engine().(*validator.Validate)
	if ok {
		val.RegisterValidation("mobile", validations.IranianMobileNumberValidator, true)
		val.RegisterValidation("password", validations.PasswordValidator, true)
	}

}

func RegisterRoutes(r *gin.Engine, cfg *config.Config) {

	api := r.Group("/api")

	v1 := api.Group("/v1")
	{
		// v1.GET("/health", func(ctx *gin.Context) {
		// 	ctx.JSON(http.StatusOK, "working!")
		// })
		health := v1.Group("/health")
		testRouter := v1.Group("/test" /*middlewares.Authentication(cfg), middlewares.Authorization([]string{constants.AdminRoleName})*/)
		usersRouter := v1.Group("/users")
		countryRouter := v1.Group("/countries", middlewares.Authentication(cfg), middlewares.Authorization([]string{constants.AdminRoleName}))
		cityRouter := v1.Group("/cities", middlewares.Authentication(cfg), middlewares.Authorization([]string{constants.AdminRoleName}))
		fileRouter := v1.Group("/files", middlewares.Authentication(cfg), middlewares.Authorization([]string{constants.AdminRoleName}))

		routers.Health(health)
		routers.TestRouter(testRouter)
		routers.UserRouters(usersRouter, cfg)
		routers.CountryRouter(countryRouter, cfg)
		routers.CityRouter(cityRouter, cfg)
		routers.FilesRouter(fileRouter, cfg)

	}

	v2 := api.Group("/v2")
	{
		health := v2.Group("/health")
		routers.Health(health)
	}

}

func RegisterSwagger(r *gin.Engine, cfg *config.Config) {
	// swag init -g cmd/main.go
	docs.SwaggerInfo.Title = "golang web api"
	docs.SwaggerInfo.Description = "golang web api"
	docs.SwaggerInfo.Version = "1.0"
	docs.SwaggerInfo.Schemes = []string{"http"}
	docs.SwaggerInfo.BasePath = "/api/"
	docs.SwaggerInfo.Host = fmt.Sprintf("localhost:%s", cfg.Server.Port)
	swaggerGroup := r.Group("/swagger")
	swaggerGroup.Use(middlewares.SwaggerBasicAuth())
	{
		swaggerGroup.GET("/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}
}
