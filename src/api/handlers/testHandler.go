package handlers

import (
	"net/http"

	"github.com/esmaeel67/golang-clean-web-api/api/helper"
	"github.com/gin-gonic/gin"
)

type TestHandler struct {
}

type Header struct {
	UserId  string
	Browser string
}

type PersonData struct {
	FirstName    string `json:"first_name" binding:"required,alpha,min=4,max=10"`
	LastName     string `json:"last_name" binding:"required,alpha,min=6,max=20"`
	MobileNumber string `json:"mobile_number" binding:"required,mobile,min=11,max=11"`
}

func NewTestHandler() *TestHandler {
	return &TestHandler{}
}

func (h *TestHandler) Test(c *gin.Context) {
	c.JSON(http.StatusOK, helper.GenerateBaseResponse("test!", true, 0))
}

func (h *TestHandler) Users(c *gin.Context) {
	c.JSON(http.StatusOK, helper.GenerateBaseResponse("users!", true, 0))
}

// UserById godoc
// @Summery UserById godoc
// @Description UserById check
// @Tags UserById
// @Accept json
// @Produce json
// @Param id path int true "user id"
// @Success 200 {object} GenerateBaseResponse "Success"
// @Failure 400 {object} GenerateBaseResponse "Failed"
// @Router /v1/test/user/{id} [get]
// @Security AuthBearer
func (h *TestHandler) UserById(c *gin.Context) {
	id := c.Param("id")
	c.JSON(http.StatusOK, gin.H{
		"result": "test",
		"id":     id,
	})
}

func (h *TestHandler) UserByUsername(c *gin.Context) {
	username := c.Param("username")
	c.JSON(http.StatusOK, gin.H{
		"result":   "UserByUsername",
		"username": username,
	})
}

func (h *TestHandler) Accounts(c *gin.Context) {

	id := c.Param("id")

	c.JSON(http.StatusOK, gin.H{
		"result": "accounts",
		"userId": id,
	})
}

func (h *TestHandler) AddUser(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"result": "AddUser",
	})
}

func (h *TestHandler) HeaderBinder1(c *gin.Context) {
	userId := c.GetHeader("UserId")

	c.JSON(http.StatusOK, gin.H{
		"Result": "HeaderBinder1",
		"userId": userId,
	})
}

func (h *TestHandler) HeaderBinder2(c *gin.Context) {
	header := Header{}
	c.BindHeader(&header)

	c.JSON(http.StatusOK, gin.H{
		"Result": "headerBinder2",
		"header": header,
	})
}

func (h *TestHandler) QueryBinder1(c *gin.Context) {
	id := c.Query("id")
	name := c.Query("name")

	c.JSON(http.StatusOK, gin.H{
		"Result": "headerBinder2",
		"id":     id,
		"name":   name,
	})
}

func (h *TestHandler) QueryBinder2(c *gin.Context) {
	ids := c.QueryArray("id")
	name := c.Query("name")
	c.JSON(http.StatusOK, gin.H{
		"Result": "headerBinder2",

		"ids":  ids,
		"name": name,
	})
}

func (h *TestHandler) UriBinder(c *gin.Context) {
	idParam := c.Param("id")
	name := c.Param("name")

	c.JSON(http.StatusOK, gin.H{
		"Result":    "headerBinder2",
		"idParam":   idParam,
		"nameParam": name,
	})
}

// BodyBinder godoc
// @Summary      BodyBinder
// @Description  BodyBinder
// @Tags         BodyBinder
// @Accept       json
// @Produce      json
// @Param        person body PersonData true "person data id"
// @Success      200  {object}  GenerateBaseResponse  "Success"
// @Failure      400  {object}  GenerateBaseResponse  "Failed"
// @Router       /v1/test/binder/body [post]
func (h *TestHandler) BodyBinder(c *gin.Context) {
	p := PersonData{}
	// c.BindJSON(&p)
	err := c.ShouldBindJSON(&p)

	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest,
			helper.GenerateBaseResponseWithValidationError("validationError", false, -1, err))
		return
	}

	c.JSON(http.StatusOK, helper.GenerateBaseResponse(
		gin.H{
			"Result": "BodyBinder",
			"Person": p,
		}, true, 0))
}

func (h *TestHandler) FormBinder(c *gin.Context) {
	p := PersonData{}
	// c.BindJSON(&p)
	err := c.Bind(&p)

	c.JSON(http.StatusOK, helper.GenerateBaseResponse(gin.H{
		"Result":     "BodyBinder",
		"Err":        err,
		"PersonData": p,
	}, true, 0))
}

func (h *TestHandler) FileBinder(c *gin.Context) {

	file, _ := c.FormFile("fileName")
	err := c.SaveUploadedFile(file, "file")
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, helper.GenerateBaseResponseWithValidationError(nil, false, -1, err))
	}
	c.JSON(http.StatusOK, helper.GenerateBaseResponse(gin.H{
		"Result": "BodyBinder",
		"file":   file.Filename,
	}, true, 0))
}
