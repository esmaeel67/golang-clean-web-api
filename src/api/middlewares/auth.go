package middlewares

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/esmaeel67/golang-clean-web-api/api/helper"
	"github.com/esmaeel67/golang-clean-web-api/config"
	"github.com/esmaeel67/golang-clean-web-api/constants"
	"github.com/esmaeel67/golang-clean-web-api/pkg/serviceErrors"
	"github.com/esmaeel67/golang-clean-web-api/services"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
)

func Authentication(cfg *config.Config) gin.HandlerFunc {

	var tokenService = services.NewTokenService(cfg)

	return func(ctx *gin.Context) {
		var err error
		claimMap := map[string]interface{}{}

		auth := ctx.GetHeader(constants.AuthorizationHeaderKey)
		fmt.Println("auth ", auth)
		token := strings.Trim(auth, "")
		fmt.Println("token ", token)
		if auth == "" {
			err = &serviceErrors.ServiceError{EndUserMessage: serviceErrors.TokenRequired}
		} else {
			claimMap, err = tokenService.GetClaims(token)
			if err != nil {
				switch err.(*jwt.ValidationError).Errors {
				case jwt.ValidationErrorExpired:
					err = &serviceErrors.ServiceError{EndUserMessage: serviceErrors.TokenExpired}
				default:
					err = &serviceErrors.ServiceError{EndUserMessage: serviceErrors.TokenExpired}
				}
			}
		}

		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, helper.GenerateBaseResponseWithError(nil, false, -2, err))
			return
		}
		ctx.Set(constants.UserIdKey, claimMap[constants.UserIdKey])
		ctx.Set(constants.FirstNameKey, claimMap[constants.FirstNameKey])
		ctx.Set(constants.LastNameKey, claimMap[constants.LastNameKey])
		ctx.Set(constants.UsernameKey, claimMap[constants.UsernameKey])
		ctx.Set(constants.EmailKey, claimMap[constants.EmailKey])
		ctx.Set(constants.MobileNumberKey, claimMap[constants.MobileNumberKey])
		ctx.Set(constants.RolesKey, claimMap[constants.RolesKey])
		ctx.Set(constants.AccessTokenExpireTimeKey, claimMap[constants.AccessTokenExpireTimeKey])
		ctx.Next()
	}
}

func Authorization(validRoles []string) gin.HandlerFunc {

	return func(ctx *gin.Context) {
		if len(ctx.Keys) == 0 {
			ctx.AbortWithStatusJSON(http.StatusForbidden, helper.GenerateBaseResponse(nil, false, helper.ForbiddenError))
			return
		}

		rolesVal := ctx.Keys[constants.RolesKey]
		fmt.Println("rolesVal list", rolesVal)

		if rolesVal == nil {
			ctx.AbortWithStatusJSON(http.StatusForbidden, helper.GenerateBaseResponse(nil, false, helper.ForbiddenError))
			return
		}

		roles := rolesVal.([]interface{})
		val := map[string]int{}

		for _, roleItem := range roles {
			val[roleItem.(string)] = 0
		}

		for _, roleItem := range validRoles {
			if _, ok := val[roleItem]; ok {
				ctx.Next()
				return
			}
		}
		ctx.AbortWithStatusJSON(http.StatusForbidden, helper.GenerateBaseResponse(nil, false, helper.ForbiddenError))
	}
}
