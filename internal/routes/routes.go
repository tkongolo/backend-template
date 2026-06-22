package routes

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"bitbucket.org/cryntra-solutions/cryntra-backend-template/internal/routes/auth"
	"bitbucket.org/cryntra-solutions/cryntra-backend-template/internal/routes/posts"
	"bitbucket.org/cryntra-solutions/cryntra-backend-template/internal/routes/users"
)

func RegisterRoutes(r *gin.Engine, db *gorm.DB) {
	api := r.Group("/api")

	auth.RegisterAuthRoutes(api, db)
	posts.RegisterPostRoutes(api, db)
	users.RegisterUserRoutes(api, db)
}
