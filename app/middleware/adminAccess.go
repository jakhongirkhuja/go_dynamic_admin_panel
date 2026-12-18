package middleware

import (
	"DynamicAdmin/app/models"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func sessionUser(c *gin.Context) (models.SessionUser, bool) {
	v, ok := c.Get("auth_user")
	if !ok {
		return models.SessionUser{}, false
	}
	u, ok := v.(models.SessionUser)
	return u, ok
}

func deny(c *gin.Context) {
	renderErrorPage(c, http.StatusForbidden, "You do not have permission to open this page.")
	c.Abort()
}

func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		if u, ok := sessionUser(c); !ok || !u.IsAdmin() {
			deny(c)
			return
		}
		c.Next()
	}
}

func allow(c *gin.Context, action models.Action, menuID int64, sameMenu func() bool) {
	u, ok := sessionUser(c)
	if !ok {
		deny(c)
		return
	}
	if u.IsAdmin() {
		c.Set("can", models.Permission{Read: true, Create: true, Update: true, Delete: true})
		c.Next()
		return
	}
	if menuID == 0 || (sameMenu != nil && !sameMenu()) {
		deny(c)
		return
	}
	p, err := models.GetMenuPermission(u.RoleID, menuID)
	if err != nil || !p.Allows(action) {
		deny(c)
		return
	}
	c.Set("can", p)
	c.Next()
}

func ContentAccess(action models.Action) gin.HandlerFunc {
	return func(c *gin.Context) {
		allow(c, action, models.MenuIDBySlug(c.Param("category")), nil)
	}
}

func SectionAccess(action models.Action) gin.HandlerFunc {
	return func(c *gin.Context) {
		menuID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
		var same func() bool
		if raw := c.Param("section_id"); raw != "" {
			same = func() bool {
				sectionID, _ := strconv.ParseInt(raw, 10, 64)
				return sectionID > 0 && models.SectionMenuID(sectionID) == menuID
			}
		}
		allow(c, action, menuID, same)
	}
}

func csrfFor(sessionToken string) string {
	m := hmac.New(sha256.New, []byte(sessionToken))
	m.Write([]byte("admin-csrf"))
	return hex.EncodeToString(m.Sum(nil))
}

func AdminCSRF() gin.HandlerFunc {
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			c.Next()
			return
		}
		want := c.GetString("csrf_token")
		got := c.GetHeader("X-CSRF-TOKEN")
		if got == "" {
			got = c.PostForm("_token")
		}
		if got == "" {
			got = c.PostForm("csrf_token")
		}
		if want == "" || !hmac.Equal([]byte(got), []byte(want)) {
			renderErrorPage(c, http.StatusForbidden, "The page has expired. Reload the page and try again.")
			c.Abort()
			return
		}
		c.Next()
	}
}
