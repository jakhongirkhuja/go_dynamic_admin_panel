package middleware

import (
	"DynamicAdmin/app/helpers"

	"github.com/gin-gonic/gin"
)

// AdminLocale picks the admin interface language from the cookie. On the first visit (or with a broken value)
// it saves the default language (Uzbek) in the cookie, so the choice always lives in the session itself.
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
