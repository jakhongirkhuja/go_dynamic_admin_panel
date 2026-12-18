package middleware

import (
	"DynamicAdmin/app/helpers"

	"github.com/gin-gonic/gin"
)

func AdminLocale() gin.HandlerFunc {
	return func(c *gin.Context) {
		saved, err := c.Cookie(helpers.AdminLocaleCookie)
		locale := helpers.NormalizeAdminLocale(saved)
		if err != nil || saved != locale {
			helpers.SetAdminLocaleCookie(c, locale)
		}
		c.Set("admin_locale", locale)
		c.Next()
	}
}
