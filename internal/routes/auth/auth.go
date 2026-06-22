package auth

import (
    "github.com/gin-gonic/gin"
    "gorm.io/gorm"

    "bitbucket.org/cryntra-solutions/cryntra-backend-template/internal/handlers"
)

func RegisterAuthRoutes(r *gin.RouterGroup, db *gorm.DB) {
    r.POST("/register", handlers.Register(db))
    r.POST("/login", handlers.Login(db))
}
