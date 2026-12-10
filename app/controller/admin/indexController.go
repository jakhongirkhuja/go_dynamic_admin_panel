package admin

import (
	"DynamicAdmin/app/controller"

	"github.com/gin-gonic/gin"
)

func Dashboard(c *gin.Context) {

	controller.RenderPage(c, "admin/pages/index", gin.H{
		"title":   "Latest News",
		"Heading": "Latest News",
		"User":    "Admin",
	})
}
