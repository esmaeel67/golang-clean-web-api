package routers

import (
	"github.com/esmaeel67/golang-clean-web-api/api/handlers"
	"github.com/gin-gonic/gin"
)

func TestRouter(r *gin.RouterGroup) {
	handler := handlers.NewTestHandler()

	// r.GET("/", middlewares.TestMiddleware(), handler.Test)
	r.GET("/", handler.Test)
	r.GET("/users", handler.Users)
	r.GET("/user/:id", handler.UserById)
	r.GET("/user/get-user-by-username/:username", handler.UserByUsername)
	r.GET("/user/:id/accounts", handler.Accounts)
	r.POST("/add-user", handler.AddUser)

	r.POST("/binder/header1", handler.HeaderBinder1)
	r.POST("/binder/header3", handler.HeaderBinder2)

	r.POST("/binder/query1", handler.QueryBinder1)
	r.POST("/binder/query2", handler.QueryBinder2)
	r.POST("binder/uri/:id/:name", handler.UriBinder)

	r.POST("binder/body", handler.BodyBinder)
	r.POST("binder/form", handler.FormBinder)
	r.POST("binder/file", handler.FileBinder)

}
