package routes

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/tkongolo/backend-template/internal/routes/auth"
	"github.com/tkongolo/backend-template/internal/routes/posts"
	"github.com/tkongolo/backend-template/internal/routes/users"
)

func RegisterRoutes(r *gin.Engine, db *gorm.DB) {
	api := r.Group("/api")

	auth.RegisterAuthRoutes(api, db)
	posts.RegisterPostRoutes(api, db)
	users.RegisterUserRoutes(api, db)
}
