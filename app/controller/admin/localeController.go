package admin

import (
	"DynamicAdmin/app/helpers"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
)

// SetAdminLocale saves the chosen interface language (POST /admin/locale, field "locale") and goes back.
func SetAdminLocale(c *gin.Context) {
	locale := c.PostForm("locale")
	if helpers.NormalizeAdminLocale(locale) != locale {
		c.String(http.StatusUnprocessableEntity, "Unknown language")
		return
	}
	helpers.SetAdminLocaleCookie(c, locale)
	c.Set("admin_locale", locale)
	c.Redirect(http.StatusFound, backPath(c))
}

// backPath is the page the form was sent from. Only the path of the Referer is used, so the redirect
// can never leave this site.
func backPath(c *gin.Context) string {
	if u, err := url.Parse(c.Request.Referer()); err == nil && strings.HasPrefix(u.Path, "/admin") {
		if u.RawQuery != "" {
			return u.Path + "?" + u.RawQuery
		}
		return u.Path
	}
	return "/admin"
}
