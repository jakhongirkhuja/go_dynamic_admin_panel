package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func registerAPIRoutes(r *gin.Engine) {
	// Все маршруты внутри группы автоматически получат префикс /api
	api := r.Group("/api")
	{
		// Проверка работоспособности API
		api.GET("/ping", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "ok"})
		})

	}
}
