package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"bitbucket.org/cryntra-solutions/cryntra-backend-template/internal/models"
)

type createPostPayload struct {
	Title string `json:"title" binding:"required"`
	Body  string `json:"body" binding:"required"`
}

func ListPosts(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var posts []models.Post
		db.Preload("User").Find(&posts)
		c.JSON(http.StatusOK, posts)
	}
}

func GetPost(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var post models.Post
		if err := db.First(&post, c.Param("id")).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		c.JSON(http.StatusOK, post)
	}
}

func CreatePost(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		uid := c.GetUint("user_id")
		var p createPostPayload
		if err := c.ShouldBindJSON(&p); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		post := models.Post{UserID: uid, Title: p.Title, Body: p.Body}
		if err := db.Create(&post).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, post)
	}
}

func ListMyPosts(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		uid := c.GetUint("user_id")
		var posts []models.Post
		db.Where("user_id = ?", uid).Find(&posts)
		c.JSON(http.StatusOK, posts)
	}
}
