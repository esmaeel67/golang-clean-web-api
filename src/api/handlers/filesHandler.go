package handlers

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"strings"

	"github.com/esmaeel67/golang-clean-web-api/api/dto"
	"github.com/esmaeel67/golang-clean-web-api/api/helper"
	"github.com/esmaeel67/golang-clean-web-api/config"
	"github.com/esmaeel67/golang-clean-web-api/services"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type FilesHandler struct {
	fileService *services.FileService
}

func NewFilesHandler(cfg *config.Config) *FilesHandler {
	return &FilesHandler{
		fileService: services.NewFileService(cfg),
	}
}

// UploadFile godoc
// @Summary Upload a new file
// @Description Upload a new file to the server
// @Tags Files
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "File to upload"
// @Param description formData string false "File description"
// @Success 201 {object} helper.BaseHttpResponse{data=dto.FileResponse}
// @Failure 400 {object} helper.BaseHttpResponse
// @Failure 409 {object} helper.BaseHttpResponse
// @Router /v1/files [post]
// @Security AuthBearer
func (h *FilesHandler) Create(ctx *gin.Context) {
	upload := dto.UploadFileRequest{}
	err := ctx.ShouldBind(&upload)

	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, helper.GenerateBaseResponseWithValidationError(nil, false, 121, err))
		return
	}

	req := dto.CreateFileRequest{}
	req.Description = upload.Description
	req.Name = upload.File.Filename
	req.MimeType = upload.File.Header.Get("Content-Type")
	req.Directory = "uploads"
	req.Name, err = saveUploadFile(upload.File, req.Directory)

	if err != nil {
		ctx.AbortWithStatusJSON(helper.TranslateErrorToStatusCode(err), helper.GenerateBaseResponseWithValidationError(nil, false, 121, err))
		return
	}

	res, err := h.fileService.Create(ctx, &req)

	if err != nil {
		ctx.AbortWithStatusJSON(helper.TranslateErrorToStatusCode(err), helper.GenerateBaseResponseWithError(nil, false, 121, err))
		return
	}
	ctx.JSON(http.StatusCreated, helper.GenerateBaseResponse(res, true, 0))

}

func saveUploadFile(file *multipart.FileHeader, directory string) (string, error) {

	randFileName := uuid.New().String()

	err := os.MkdirAll(directory, os.ModePerm)

	if err != nil {
		return "", err
	}

	fileName := file.Filename
	fileNameArr := strings.Split(fileName, ".")
	fileExt := fileNameArr[len(fileNameArr)-1]

	fileName = fmt.Sprintf("%s.%s", randFileName, fileExt)
	dst := fmt.Sprintf("%s/%s", directory, fileName)

	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	out, err := os.Create(dst)
	if err != nil {
		return "", err
	}

	defer out.Close()
	// save file
	_, err = io.Copy(out, src)
	return fileName, nil

}
