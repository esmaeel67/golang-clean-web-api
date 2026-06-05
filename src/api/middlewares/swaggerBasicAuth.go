package middlewares

import "github.com/gin-gonic/gin"

func SwaggerBasicAuth() gin.HandlerFunc {
	return gin.BasicAuth(gin.Accounts{
		"admin":  "admin",
		"viewer": "viewerpass",
	})

}
