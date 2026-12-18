package middleware

import (
	"DynamicAdmin/app/helpers"
	"DynamicAdmin/app/models"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

const AdminSessionCookie = "admin_session"

func AdminIPGuard() gin.HandlerFunc {
	return func(c *gin.Context) {
		s, err := models.GetSetting()
		if err != nil {
			log.Printf("AdminIPGuard GetSetting error: %v", err)
			c.AbortWithStatus(http.StatusServiceUnavailable)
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
			models.DeleteAdminSession(token)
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
