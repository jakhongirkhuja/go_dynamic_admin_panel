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
	}
}
