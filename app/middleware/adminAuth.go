package middleware

import (
	"DynamicAdmin/app/helpers"
	"DynamicAdmin/app/models"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

// AdminSessionCookie holds the token of the login (the hash of it is in admin_sessions).
const AdminSessionCookie = "admin_session"

// AdminIPGuard closes the whole /admin area for other IP addresses when "admin_ips" is set in the settings:
// they are sent to the main page, and the panel does not even show that it exists.
func AdminIPGuard() gin.HandlerFunc {
	return func(c *gin.Context) {
		s, err := models.GetSetting()
		if err != nil {
			log.Printf("AdminIPGuard GetSetting error: %v", err)
			c.AbortWithStatus(http.StatusServiceUnavailable) // without the settings the restriction is unknown: stay closed
			return
		}
		if !helpers.AdminIPAllowed(s.AdminIPs, c.ClientIP()) {
			c.Redirect(http.StatusFound, "/")
			c.Abort()
			return
		}
		c.Next()
	}
}

// AdminAuth lets only signed-in, active users with an active role through. The rest go to the login page.
func AdminAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(AdminSessionCookie)
		if err == nil && token != "" {
			u, err := models.GetSessionUser(token)
			if err == nil && u.Status && u.RoleActive {
				c.Set("auth_user", u)
				c.Set("csrf_token", csrfFor(token))
				c.Next()
				return
			}
			models.DeleteAdminSession(token) // expired, user switched off or deleted
			ClearAdminSessionCookie(c)
		}
		c.Redirect(http.StatusSeeOther, "/admin/login")
		c.Abort()
	}
}

func SetAdminSessionCookie(c *gin.Context, token string) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: AdminSessionCookie, Value: token, Path: "/", HttpOnly: true,
		Secure: c.Request.TLS != nil, SameSite: http.SameSiteLaxMode,
	})
}

func ClearAdminSessionCookie(c *gin.Context) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: AdminSessionCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true,
		Secure: c.Request.TLS != nil, SameSite: http.SameSiteLaxMode,
	})
}
