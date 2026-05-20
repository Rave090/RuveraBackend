package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/pravakarpaudel/RuveraAi/internal/handlers"
)

func Register(r *gin.Engine) {
	api := r.Group("/api/v1")
	{
		api.GET("/health", handlers.Health)
	}
}
