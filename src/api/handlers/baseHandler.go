package handlers

import (
	"context"
	"net/http"
	"strconv"

	"github.com/esmaeel67/golang-clean-web-api/api/helper"
	"github.com/esmaeel67/golang-clean-web-api/config"
	"github.com/esmaeel67/golang-clean-web-api/pkg/logging"
	"github.com/gin-gonic/gin"
)

var logger = logging.NewLogger(config.GetConfig())

func Create[Ti any, To any](ctx *gin.Context, caller func(ctx context.Context, req *Ti) (*To, error)) {

	req := new(Ti)
	err := ctx.ShouldBindJSON(req)

	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, helper.GenerateBaseResponseWithValidationError(nil, false, helper.ValidationError, err))
		return
	}

	res, err := caller(ctx, req)

	if err != nil {
		ctx.AbortWithStatusJSON(helper.TranslateErrorToStatusCode(err), helper.GenerateBaseResponseWithError(nil, false, helper.InternalError, err))
		return
	}
	ctx.JSON(http.StatusCreated, helper.GenerateBaseResponse(res, true, helper.Success))
}

func Update[Ti any, To any](ctx *gin.Context, caller func(ctx context.Context, id int, req *Ti) (*To, error)) {
	id, _ := strconv.Atoi(ctx.Params.ByName("id"))

	req := new(Ti)
	err := ctx.ShouldBindJSON(&req)
	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, helper.GenerateBaseResponseWithValidationError(nil, false, helper.ValidationError, err))
		return
	}

	res, err := caller(ctx, id, req)
	if err != nil {
		ctx.AbortWithStatusJSON(helper.TranslateErrorToStatusCode(err), helper.GenerateBaseResponseWithError(nil, false, helper.InternalError, err))
		return
	}
	ctx.JSON(http.StatusOK, helper.GenerateBaseResponse(res, true, helper.Success))
}

func Delete(ctx *gin.Context, caller func(ctx context.Context, id int) error) {
	id, _ := strconv.Atoi(ctx.Params.ByName("id"))
	if id == 0 {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, helper.GenerateBaseResponse(nil, false, helper.ValidationError))
		return
	}
	err := caller(ctx, id)

	if err != nil {
		ctx.AbortWithStatusJSON(helper.TranslateErrorToStatusCode(err), helper.GenerateBaseResponseWithError(nil, false, helper.InternalError, err))
		return
	}
	ctx.JSON(http.StatusAccepted, helper.GenerateBaseResponse(nil, true, helper.Success))
}

func GetById[To any](ctx *gin.Context, caller func(ctx context.Context, id int) (*To, error)) {
	id, _ := strconv.Atoi(ctx.Params.ByName("id"))
	if id == 0 {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, helper.GenerateBaseResponse(nil, false, helper.ValidationError))
		return
	}
	dto, err := caller(ctx, id)
	if err != nil {
		ctx.AbortWithStatusJSON(helper.TranslateErrorToStatusCode(err), helper.GenerateBaseResponseWithError(nil, false, helper.InternalError, err))
		return
	}
	ctx.JSON(http.StatusOK, helper.GenerateBaseResponse(dto, true, helper.Success))
}
