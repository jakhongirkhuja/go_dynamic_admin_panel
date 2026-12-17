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

		users := admin.Group("/users")
		{
			users.GET("", controller.IndexUsers)
			users.GET("/create", controller.ShowCreateUserForm)
			users.POST("", controller.CreateUser)
			users.GET("/:id/edit", controller.ShowEditUserForm)
			users.POST("/:id/update", controller.UpdateUser)
			users.POST("/:id/delete", controller.DeleteUser)
			users.POST("/:id/status", controller.UpdateUserStatus)
		}

		roles := admin.Group("/roles")
		{
			roles.GET("", controller.IndexRoles)
			roles.GET("/create", controller.ShowCreateRoleForm)
			roles.POST("", controller.CreateRole)
			roles.GET("/:id/edit", controller.ShowEditRoleForm)
			roles.POST("/:id/update", controller.UpdateRole)
			roles.POST("/:id/delete", controller.DeleteRole)
			roles.POST("/:id/status", controller.UpdateRoleStatus)
		}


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
			menus.GET("/:id", controller.ShowMenu)
			menus.GET("/:id/edit", controller.ShowEditMenuForm)
			menus.POST("/:id/update", controller.UpdateMenu)
			menus.POST("/:id/delete", controller.DeleteMenu)

			// called by the media modal (edit form)
			menus.POST("/:id/images/upload", controller.MenuImageStore.UploadHandler)
			menus.POST("/:id/images/order", controller.MenuImageStore.OrderHandler)
			menus.POST("/:id/images/main", controller.MenuImageStore.MainHandler)
			menus.POST("/:id/images/delete", controller.MenuImageStore.DeleteHandler)

			menus.POST("/:id/status", controller.UpdateMenuStatus) // новое (переключатель)
			menus.POST("/:id/sort", controller.UpdateMenuSort)     // новое
		}

		socials := admin.Group("/social-links")
		{
			socials.GET("", controller.IndexSocials)
			socials.GET("/create", controller.ShowCreateSocialForm)
			socials.POST("", controller.CreateSocial)
			socials.GET("/:id/edit", controller.ShowEditSocialForm)
			socials.POST("/:id/update", controller.UpdateSocial)
			socials.POST("/:id/delete", controller.DeleteSocial)
			socials.POST("/:id/status", controller.UpdateSocialStatus)
		}

		contents := admin.Group("/content/:category")
		{
			contents.GET("", controller.IndexContents)
			contents.GET("/create", controller.ShowCreateContentForm)
			contents.POST("/store", controller.CreateContent)
			contents.GET("/settings", controller.ContentSettings)
			contents.POST("/settings", controller.UpdateContentSettings)

			contents.GET("/item/:id/edit", controller.ShowEditContentForm)
			contents.POST("/item/:id/update", controller.UpdateContent)
			contents.POST("/item/:id/delete", controller.DeleteContent)
			contents.POST("/item/:id/status", controller.UpdateContentStatus)

			// called by the media modal (edit form)
			contents.POST("/item/:id/images/upload", controller.ContentImageStore.UploadHandler)
			contents.POST("/item/:id/images/order", controller.ContentImageStore.OrderHandler)
			contents.POST("/item/:id/images/main", controller.ContentImageStore.MainHandler)
			contents.POST("/item/:id/images/delete", controller.ContentImageStore.DeleteHandler)
		}

		// Sections of a page menu: /admin/pages/<slug>/section/<menu id>/...
		sections := admin.Group("/pages/:slug/section/:id")
		{
			sections.GET("/items", controller.IndexSections)
			sections.GET("/create", controller.ShowCreateSectionForm)
			sections.POST("/store", controller.CreateSection)
			sections.GET("/settings", controller.SectionSettings)
			sections.POST("/settings", controller.UpdateSectionSettings)

			sections.GET("/item/:section_id/edit", controller.ShowEditSectionForm)
			sections.POST("/item/:section_id/update", controller.UpdateSection)
			sections.POST("/item/:section_id/delete", controller.DeleteSection)
			sections.POST("/item/:section_id/status", controller.UpdateSectionStatus)
			sections.POST("/item/:section_id/sort", controller.UpdateSectionSort)

			// called by the media modal
			sections.POST("/item/:section_id/images/upload", controller.SectionImageStore.UploadHandler)
			sections.POST("/item/:section_id/images/order", controller.SectionImageStore.OrderHandler)
			sections.POST("/item/:section_id/images/main", controller.SectionImageStore.MainHandler)
			sections.POST("/item/:section_id/images/delete", controller.SectionImageStore.DeleteHandler)
		}
	}
}
