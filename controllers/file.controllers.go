package controllers

import (
	"FUS/models"
	"FUS/utils"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const uploadDir = "./uploads"
const maxFileSize = 100 * 1024 * 1024 // 100MB

func UploadFile(c *gin.Context) {
	userId, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	var user models.User
	if err := utils.DB.First(&user, userId).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not fetch user"})
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no file provided"})
		return
	}

	if file.Size > maxFileSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file too large, limit is 100MB"})
		return
	}

	filename := filepath.Base(file.Filename)
	if filename == "." || filename == ".." || filename == string(filepath.Separator) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid filename"})
		return
	}

	userDir := filepath.Join(uploadDir, user.Username)
	if err := os.MkdirAll(userDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user directory"})
		return
	}

	dst := filepath.Join(userDir, filename)

	// Optional but recommended:
	// Prevent accidentally overwriting an existing file with the same name.
	if _, err := os.Stat(dst); err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "file already exists"})
		return
	} else if !os.IsNotExist(err) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to check file"})
		return
	}

	if err := c.SaveUploadedFile(file, dst); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save file"})
		return
	}

	fileModel := models.File{
		UserId:   user.ID,
		Path:     dst,
		FileName: filename,
		Size:     file.Size,
	}

	if err := utils.DB.Create(&fileModel).Error; err != nil {
		// If DB insert fails, remove the saved file from disk.
		_ = os.Remove(dst)

		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create file record"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":  "file uploaded successfully",
		"fileName": filename,
		"url":      fmt.Sprintf("/files/%s", filename),
	})
}

func ListFiles(c *gin.Context) {
	userId, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	var files []models.File
	if err := utils.DB.Where("user_id = ?", userId).Find(&files).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error fetching files"})
		return
	}

	c.JSON(http.StatusOK, files)
}

func GetFiles(c *gin.Context) {
	userId, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	filename := filepath.Base(c.Param("filename"))
	if filename == "." || filename == ".." || filename == string(filepath.Separator) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid filename"})
		return
	}

	var fileRecord models.File
	if err := utils.DB.
		Where("user_id = ? AND file_name = ?", userId, filename).
		First(&fileRecord).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch file"})
		return
	}

	filePath := fileRecord.Path

	if _, err := os.Stat(filePath); err != nil {
		if os.IsNotExist(err) {
			c.JSON(http.StatusNotFound, gin.H{"error": "file not found on disk"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to access file"})
		return
	}

	c.File(filePath)
}

func DeleteFiles(c *gin.Context) {
	userId, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	filename := filepath.Base(c.Param("filename"))
	if filename == "." || filename == ".." || filename == string(filepath.Separator) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid filename"})
		return
	}

	var fileRecord models.File
	if err := utils.DB.
		Where("user_id = ? AND file_name = ?", userId, filename).
		First(&fileRecord).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch file"})
		return
	}

	filePath := fileRecord.Path

	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete file from disk"})
		return
	}

	if err := utils.DB.Delete(&fileRecord).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete file from db"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "file deleted successfully"})
}
