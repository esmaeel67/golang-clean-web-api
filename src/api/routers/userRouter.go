package routers

import (
	"github.com/esmaeel67/golang-clean-web-api/api/handlers"
	"github.com/esmaeel67/golang-clean-web-api/api/middlewares"
	"github.com/esmaeel67/golang-clean-web-api/config"
	"github.com/gin-gonic/gin"
)

func UserRouters(router *gin.RouterGroup, cfg *config.Config) {

	userHandler := handlers.NewUserHandler(cfg)
	router.POST("/send-otp", middlewares.OtpLimiter(cfg), userHandler.SendOtp)
	router.POST("/login-by-username", middlewares.OtpLimiter(cfg), userHandler.LoginByUsername)
	router.POST("/register-by-username", middlewares.OtpLimiter(cfg), userHandler.RegisterByUsername)
	router.POST("/register-login-by-mobile-number", middlewares.OtpLimiter(cfg), userHandler.RegisterLoginByMobileRequest)
}
