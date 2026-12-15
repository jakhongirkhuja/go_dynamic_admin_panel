package routes

import (
	controller "DynamicAdmin/app/controller/admin"
	"DynamicAdmin/app/middleware"

	"github.com/gin-gonic/gin"
)

func registerAdminRoutes(r *gin.Engine) {
	r.Use(middleware.ErrorHandler())
	admin := r.Group("/admin")
	{
		admin.GET("/", controller.Dashboard)
		admin.GET("/users", controller.GetUsers)
		admin.PATCH("/users/:id/role", controller.AssignRole)

		posts := admin.Group("/posts")
		{
			posts.GET("", controller.IndexPosts)
			posts.GET("/new", controller.ShowCreatePostForm)
			posts.POST("", controller.CreatePost)
			posts.GET("/:id", controller.ShowPost)
			posts.GET("/:id/edit", controller.ShowEditPostForm)
			posts.POST("/:id/update", controller.UpdatePost)
			posts.POST("/:id/delete", controller.DeletePost)
		}
		admin.GET("/langs-status/:id", controller.ToggleLangStatus)

		langs := admin.Group("/langs")
		{
			langs.GET("", controller.IndexLangs)
			langs.GET("/new", controller.ShowCreateLangForm)
			langs.GET("/create", controller.ShowCreateLangForm)
			langs.POST("", controller.CreateLang)
			langs.GET("/:id", controller.ShowLang)
			langs.GET("/:id/edit", controller.ShowEditLangForm)
			langs.POST("/:id/update", controller.UpdateLang)
			langs.POST("/:id/delete", controller.DeleteLang)
		}
		menus := admin.Group("/menus")
		{
			menus.GET("", controller.IndexMenus)
			menus.GET("/new", controller.ShowCreateMenuForm)
			menus.GET("/create", controller.ShowCreateMenuForm)
			menus.GET("/settings", controller.MenuSettings)
			menus.POST("/settings", controller.UpdateMenuSettings)
			menus.POST("", controller.CreateMenu)
			menus.POST("/sort-order", controller.UpdateMenusSortOrder) // новое (drag-and-drop)
			menus.POST("/images/delete", controller.DeleteMenuImage)   // новое
			menus.GET("/:id", controller.ShowMenu)
			menus.GET("/:id/edit", controller.ShowEditMenuForm)
			menus.POST("/:id/update", controller.UpdateMenu)
			menus.POST("/:id/delete", controller.DeleteMenu)
			menus.POST("/:id/status", controller.UpdateMenuStatus) // новое (переключатель)
			menus.POST("/:id/sort", controller.UpdateMenuSort)     // новое
		}
	}
}
