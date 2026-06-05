package handlers

import (
	"net/http"

	"github.com/esmaeel67/golang-clean-web-api/api/dto"
	"github.com/esmaeel67/golang-clean-web-api/api/helper"
	"github.com/esmaeel67/golang-clean-web-api/config"
	"github.com/esmaeel67/golang-clean-web-api/services"
	"github.com/gin-gonic/gin"
	// Add this if needed
)

type UserHandler struct {
	userService *services.UserService
}

func NewUserHandler(cfg *config.Config) *UserHandler {
	return &UserHandler{
		userService: services.NewUserService(cfg),
	}
}

// LoginByUsername godoc
// @Summary login by username
// @Description login by username
// @Tags Users
// @Accept json
// @Produce json
// @Param Request body dto.LoginByUsernameRequest true "LoginByUsernameRequest"
// @Success 200 {object} helper.BaseHttpResponse{result=any,success=boolean,resultCode=integer} "Success"
// @Failure 400 {object} helper.BaseHttpResponse "Validation Failed"
// @Failure 409 {object} helper.BaseHttpResponse{error=any,success=boolean,resultCode=integer} "Conflict"
// @Router /v1/users/login-by-username [post]
func (h *UserHandler) LoginByUsername(c *gin.Context) {
	req := new(dto.LoginByUsernameRequest)
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, helper.GenerateBaseResponseWithError(nil, false, -1, err))
		return
	}
	accessToken, err := h.userService.LoginByUsername(req)
	if err != nil {
		c.AbortWithStatusJSON(helper.TranslateErrorToStatusCode(err), helper.GenerateBaseResponseWithError(nil, false, -1, err))
		return
	}

	c.JSON(http.StatusOK, helper.GenerateBaseResponse(accessToken, true, 0))

}

// RegisterByUsername godoc
// @Summary register by username
// @Description register by username
// @Tags Users
// @Accept json
// @Produce json
// @Param Request body dto.RegisterByUsernameRequest true "RegisterUserByUsernameRequest"
// @Success 200 {object} helper.BaseHttpResponse{result=any,success=boolean,resultCode=integer} "Success"
// @Failure 400 {object} helper.BaseHttpResponse "Validation Failed"
// @Failure 409 {object} helper.BaseHttpResponse{error=any,success=boolean,resultCode=integer} "Conflict"
// @Router /v1/users/register-by-username [post]
func (h *UserHandler) RegisterByUsername(c *gin.Context) {
	req := new(dto.RegisterByUsernameRequest)
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, helper.GenerateBaseResponseWithValidationError(nil, false, -1, err))
		return
	}
	err = h.userService.RegisterByUsername(req)

	if err != nil {
		c.AbortWithStatusJSON(helper.TranslateErrorToStatusCode(err), helper.GenerateBaseResponseWithError(nil, false, -1, err))
		return
	}
	c.JSON(http.StatusCreated, helper.GenerateBaseResponse(nil, true, 0))

}

// RegisterLoginByMobileRequest godoc
// @Summary register/login by mobileNumber
// @Description register/login by mobileNumber
// @Tags Users
// @Accept json
// @Produce json
// @Param Request body dto.RegisterLoginByMobileRequest true "RegisterLoginByMobileRequest"
// @Success 200 {object} helper.BaseHttpResponse{result=any,success=boolean,resultCode=integer} "Success"
// @Failure 400 {object} helper.BaseHttpResponse "Validation Failed"
// @Failure 409 {object} helper.BaseHttpResponse{error=any,success=boolean,resultCode=integer} "Conflict"
// @Router /v1/users/register-login-by-mobile-number [post]
func (h *UserHandler) RegisterLoginByMobileRequest(c *gin.Context) {
	req := new(dto.RegisterLoginByMobileRequest)

	err := c.ShouldBindJSON(&req)

	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, helper.GenerateBaseResponseWithValidationError(nil, false, -1, err))
		return
	}
	token, err := h.userService.RegisterLoginByMobileNumber(req)

	if err != nil {
		c.AbortWithStatusJSON(helper.TranslateErrorToStatusCode(err), helper.GenerateBaseResponseWithError(nil, false, -1, err))
		return
	}

	// call internal sms service
	c.JSON(http.StatusCreated, helper.GenerateBaseResponse(token, true, 0))
}

// SendOtp godoc
// @Summary Send OTP to user
// @Description Send one-time password to user's phone number for verification
// @Tags Users
// @Accept json
// @Produce json
// @Param Request body dto.GetOtpRequest true "Get OTP Request"
// @Success 200 {object} helper.BaseHttpResponse{result=any,success=boolean,resultCode=integer} "Success"
// @Failure 400 {object} helper.BaseHttpResponse "Validation Failed"
// @Failure 409 {object} helper.BaseHttpResponse{error=any,success=boolean,resultCode=integer} "Conflict"
// @Router /v1/users/send-otp [post]
func (u *UserHandler) SendOtp(c *gin.Context) {

	req := new(dto.GetOtpRequest)

	err := c.ShouldBindJSON(&req)

	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, helper.GenerateBaseResponseWithValidationError(nil, false, -1, err))
		return
	}
	err = u.userService.SendOtp(req)

	if err != nil {
		c.AbortWithStatusJSON(helper.TranslateErrorToStatusCode(err), helper.GenerateBaseResponseWithError(nil, false, -1, err))
		return
	}

	// call internal sms service
	c.JSON(http.StatusCreated, helper.GenerateBaseResponse(nil, true, 0))
}
