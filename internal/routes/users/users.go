package users

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"bitbucket.org/cryntra-solutions/cryntra-backend-template/internal/handlers"
	"bitbucket.org/cryntra-solutions/cryntra-backend-template/internal/middleware"
)

func RegisterUserRoutes(r *gin.RouterGroup, db *gorm.DB) {
	auth := r.Group("")
	auth.Use(middleware.AuthMiddleware())
	auth.GET("/user/posts", handlers.ListMyPosts(db))
}
