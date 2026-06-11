package controllers

import (
	"fmt"
	"net/http"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
)

const uploadDir = "./uploads"
const serverURL = "http://localhost:8000"

func UploadImage(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusNotFound, "File not found")
		return
	}

	filename := fmt.Sprintf("%d-blog-%s", time.Now().UnixMilli(), file.Filename)
	savePath := filepath.Join(uploadDir, filename)

	if err := c.SaveUploadedFile(file, savePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"msg": "Failed to save file"})
		return
	}

	imageURL := fmt.Sprintf("%s/file/%s", serverURL, filename)
	c.JSON(http.StatusOK, imageURL)
}

func GetImage(c *gin.Context) {
	filename := c.Param("filename")
	filePath := filepath.Join(uploadDir, filename)
	c.File(filePath)
}
