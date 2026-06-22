package posts

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/tkongolo/backend-template/internal/handlers"
	"github.com/tkongolo/backend-template/internal/middleware"
)

func RegisterPostRoutes(r *gin.RouterGroup, db *gorm.DB) {
	r.GET("/posts", handlers.ListPosts(db))
	r.GET("/posts/:id", handlers.GetPost(db))

	auth := r.Group("")
	auth.Use(middleware.AuthMiddleware())
	auth.POST("/posts", handlers.CreatePost(db))
}
