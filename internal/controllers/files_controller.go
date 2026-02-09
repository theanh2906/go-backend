package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/theanh2906/go-backend/internal/services"
)

type FilesController struct {
	fileService *services.FileService
}

func NewFilesController(fileService *services.FileService) *FilesController {
	return &FilesController{fileService: fileService}
}

func (f *FilesController) Upload(c *gin.Context) {
	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	files := form.File["files"]
	if len(files) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No files provided"})
		return
	}

	var uploadedFiles []gin.H
	for _, file := range files {
		src, err := file.Open()
		if err != nil {
			continue
		}

		fileInfo, err := f.fileService.SaveFile(file.Filename, src)
		src.Close()

		if err != nil {
			continue
		}

		uploadedFiles = append(uploadedFiles, gin.H{
			"name": fileInfo.Name,
			"size": fileInfo.Size,
			"type": fileInfo.ContentType,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Files uploaded successfully",
		"files":   uploadedFiles,
	})
}

func (f *FilesController) Download(c *gin.Context) {
	filename := c.Param("filename")

	file, fileInfo, err := f.fileService.GetFile(filename)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
		return
	}
	defer file.Close()

	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.Header("Content-Type", fileInfo.ContentType)
	c.File(fileInfo.Path)
}

func (f *FilesController) GetInfo(c *gin.Context) {
	filename := c.Param("filename")

	_, fileInfo, err := f.fileService.GetFile(filename)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"name":          fileInfo.Name,
		"size":          fileInfo.Size,
		"sizeFormatted": f.fileService.FormatBytes(fileInfo.Size),
		"contentType":   fileInfo.ContentType,
	})
}

func (f *FilesController) UploadToFirebase(c *gin.Context) {
	// Placeholder for Firebase Storage upload
	c.JSON(http.StatusNotImplemented, gin.H{
		"message": "Firebase Storage upload - to be implemented",
	})
}

func (f *FilesController) CreateFirebaseFolder(c *gin.Context) {
	// Placeholder for Firebase Storage folder creation
	c.JSON(http.StatusNotImplemented, gin.H{
		"message": "Firebase Storage folder creation - to be implemented",
	})
}

func (f *FilesController) DownloadFromFirebase(c *gin.Context) {
	// Placeholder for Firebase Storage download
	c.JSON(http.StatusNotImplemented, gin.H{
		"message": "Firebase Storage download - to be implemented",
	})
}

func (f *FilesController) DeleteFromFirebase(c *gin.Context) {
	// Placeholder for Firebase Storage delete
	c.JSON(http.StatusNotImplemented, gin.H{
		"message": "Firebase Storage delete - to be implemented",
	})
}
