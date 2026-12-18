package routes

import (
	controller "DynamicAdmin/app/controller/admin"
	"DynamicAdmin/app/middleware"
	"DynamicAdmin/app/models"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func registerAdminRoutes(r *gin.Engine) {
	r.Use(middleware.ErrorHandler())
	admin := r.Group("/admin")
	admin.Use(middleware.AdminLocale(), middleware.AdminIPGuard())
	admin.GET("/login", controller.ShowLogin)
	admin.POST("/login", controller.Login)
	admin.GET("/login/captcha", controller.LoginCaptcha)

	admin = admin.Group("")
	admin.Use(middleware.AdminAuth(), middleware.AdminCSRF())
	{
		admin.GET("/", controller.Dashboard)
		admin.POST("/logout", controller.Logout)
		admin.POST("/locale", controller.SetAdminLocale)

		adminOnly := admin.Group("", middleware.AdminOnly())

		users := adminOnly.Group("/users")
		{
			users.GET("", controller.IndexUsers)
			users.GET("/create", controller.ShowCreateUserForm)
			users.POST("", controller.CreateUser)
			users.GET("/:id/edit", controller.ShowEditUserForm)
			users.POST("/:id/update", controller.UpdateUser)
			users.POST("/:id/delete", controller.DeleteUser)
			users.POST("/:id/status", controller.UpdateUserStatus)
		}

		roles := adminOnly.Group("/roles")
		{
			roles.GET("", controller.IndexRoles)
			roles.GET("/create", controller.ShowCreateRoleForm)
			roles.POST("", controller.CreateRole)
			roles.GET("/:id/edit", controller.ShowEditRoleForm)
			roles.POST("/:id/update", controller.UpdateRole)
			roles.POST("/:id/delete", controller.DeleteRole)
			roles.POST("/:id/status", controller.UpdateRoleStatus)
		}

		posts := adminOnly.Group("/posts")
		{
			posts.GET("", controller.IndexPosts)
			posts.GET("/new", controller.ShowCreatePostForm)
			posts.POST("", controller.CreatePost)
			posts.GET("/:id", controller.ShowPost)
			posts.GET("/:id/edit", controller.ShowEditPostForm)
			posts.POST("/:id/update", controller.UpdatePost)
			posts.POST("/:id/delete", controller.DeletePost)
		}

		forms := adminOnly.Group("/forms")
		{
			forms.GET("/index/:type", controller.IndexForms)
			forms.GET("/:id", controller.ShowForm)
			forms.POST("/:id/delete", controller.DeleteForm)
		}
		settings := adminOnly.Group("/settings")
		{
			settings.GET("", controller.ShowSettings)
			settings.POST("", controller.SaveSettings)
			settings.POST("/:id/images/upload", controller.SettingImageStore.UploadHandler)
			settings.POST("/:id/images/order", controller.SettingImageStore.OrderHandler)
			settings.POST("/:id/images/main", controller.SettingImageStore.MainHandler)
			settings.POST("/:id/images/delete", controller.SettingImageStore.DeleteHandler)
		}
		adminOnly.GET("/langs-status/:id", controller.ToggleLangStatus)

		langs := adminOnly.Group("/langs")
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
		menus := adminOnly.Group("/menus")
		{
			menus.GET("", controller.IndexMenus)
			menus.GET("/new", controller.ShowCreateMenuForm)
			menus.GET("/create", controller.ShowCreateMenuForm)
			menus.GET("/settings", controller.MenuSettings)
			menus.POST("/settings", controller.UpdateMenuSettings)
			menus.POST("", controller.CreateMenu)
			menus.POST("/sort-order", controller.UpdateMenusSortOrder)
			menus.GET("/:id", controller.ShowMenu)
			menus.GET("/:id/edit", controller.ShowEditMenuForm)
			menus.POST("/:id/update", controller.UpdateMenu)
			menus.POST("/:id/delete", controller.DeleteMenu)

			menus.POST("/:id/images/upload", controller.MenuImageStore.UploadHandler)
			menus.POST("/:id/images/order", controller.MenuImageStore.OrderHandler)
			menus.POST("/:id/images/main", controller.MenuImageStore.MainHandler)
			menus.POST("/:id/images/delete", controller.MenuImageStore.DeleteHandler)

			menus.POST("/:id/status", controller.UpdateMenuStatus)
			menus.POST("/:id/sort", controller.UpdateMenuSort)
		}

		socials := adminOnly.Group("/social-links")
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
			contents.GET("", middleware.ContentAccess(models.ActionRead), controller.IndexContents)
			contents.GET("/create", middleware.ContentAccess(models.ActionCreate), controller.ShowCreateContentForm)
			contents.POST("/store", middleware.ContentAccess(models.ActionCreate), controller.CreateContent)
			contents.GET("/settings", middleware.ContentAccess(models.ActionUpdate), controller.ContentSettings)
			contents.POST("/settings", middleware.ContentAccess(models.ActionUpdate), controller.UpdateContentSettings)

			contents.GET("/item/:id/edit", middleware.ContentAccess(models.ActionUpdate), controller.ShowEditContentForm)
			contents.POST("/item/:id/update", middleware.ContentAccess(models.ActionUpdate), controller.UpdateContent)
			contents.POST("/item/:id/delete", middleware.ContentAccess(models.ActionDelete), controller.DeleteContent)
			contents.POST("/item/:id/status", middleware.ContentAccess(models.ActionUpdate), controller.UpdateContentStatus)

			contents.POST("/item/:id/images/upload", middleware.ContentAccess(models.ActionUpdate), controller.ContentImageStore.UploadHandler)
			contents.POST("/item/:id/images/order", middleware.ContentAccess(models.ActionUpdate), controller.ContentImageStore.OrderHandler)
			contents.POST("/item/:id/images/main", middleware.ContentAccess(models.ActionUpdate), controller.ContentImageStore.MainHandler)
			contents.POST("/item/:id/images/delete", middleware.ContentAccess(models.ActionUpdate), controller.ContentImageStore.DeleteHandler)
		}

		sections := admin.Group("/pages/:slug/section/:id")
		{
			sections.GET("/items", middleware.SectionAccess(models.ActionRead), controller.IndexSections)
			sections.GET("/create", middleware.SectionAccess(models.ActionCreate), controller.ShowCreateSectionForm)
			sections.POST("/store", middleware.SectionAccess(models.ActionCreate), controller.CreateSection)
			sections.GET("/settings", middleware.SectionAccess(models.ActionUpdate), controller.SectionSettings)
			sections.POST("/settings", middleware.SectionAccess(models.ActionUpdate), controller.UpdateSectionSettings)

			sections.GET("/items/:parent_id/:group_id", middleware.SectionAccess(models.ActionRead), controller.IndexSections)
			sections.GET("/create/:parent_id/:group_id", middleware.SectionAccess(models.ActionCreate), controller.ShowCreateSectionForm)
			sections.POST("/store/:parent_id/:group_id", middleware.SectionAccess(models.ActionCreate), controller.CreateSection)
			sections.GET("/settings/:parent_id", middleware.SectionAccess(models.ActionUpdate), controller.SectionGroupSettings)
			sections.POST("/settings/:parent_id", middleware.SectionAccess(models.ActionUpdate), controller.UpdateSectionGroupSettings)
			sections.GET("/settings/:parent_id/:group_id", middleware.SectionAccess(models.ActionUpdate), controller.SectionGroupSettings)
			sections.POST("/settings/:parent_id/:group_id", middleware.SectionAccess(models.ActionUpdate), controller.UpdateSectionGroupSettings)
			sections.POST("/settings/:parent_id/:group_id/delete", middleware.SectionAccess(models.ActionDelete), controller.DeleteSectionGroup)

			sections.GET("/item/:section_id/edit", middleware.SectionAccess(models.ActionUpdate), controller.ShowEditSectionForm)
			sections.POST("/item/:section_id/update", middleware.SectionAccess(models.ActionUpdate), controller.UpdateSection)
			sections.POST("/item/:section_id/delete", middleware.SectionAccess(models.ActionDelete), controller.DeleteSection)
			sections.POST("/item/:section_id/status", middleware.SectionAccess(models.ActionUpdate), controller.UpdateSectionStatus)
			sections.POST("/item/:section_id/sort", middleware.SectionAccess(models.ActionUpdate), controller.UpdateSectionSort)

			sections.POST("/item/:section_id/images/upload", middleware.SectionAccess(models.ActionUpdate), controller.SectionImageStore.UploadHandler)
			sections.POST("/item/:section_id/images/order", middleware.SectionAccess(models.ActionUpdate), controller.SectionImageStore.OrderHandler)
			sections.POST("/item/:section_id/images/main", middleware.SectionAccess(models.ActionUpdate), controller.SectionImageStore.MainHandler)
			sections.POST("/item/:section_id/images/delete", middleware.SectionAccess(models.ActionUpdate), controller.SectionImageStore.DeleteHandler)
		}
	}
}

func registerAdminFallback(r *gin.Engine) {
	r.NoRoute(func(c *gin.Context) {
		p := c.Request.URL.Path
		if p == "/admin" || strings.HasPrefix(p, "/admin/") {
			c.Redirect(http.StatusSeeOther, "/admin/")
			return
		}
		middleware.NotFoundHandler()(c)
	})
}
