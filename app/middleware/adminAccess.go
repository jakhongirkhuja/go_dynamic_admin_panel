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

// AdminOnly closes users, roles, menus, settings, forms and the other site-wide resources for everybody
// except administrators (like in Laravel).
func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		if u, ok := sessionUser(c); !ok || !u.IsAdmin() {
			deny(c)
			return
		}
		c.Next()
	}
}

// allow lets administrators through, and other users only when their role has the right in the menu.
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
	c.Set("can", p) // pages hide the buttons the role does not have
	c.Next()
}

// ContentAccess guards /admin/content/:category/...: the menu with the slug of the category must give the right.
func ContentAccess(action models.Action) gin.HandlerFunc {
	return func(c *gin.Context) {
		allow(c, action, models.MenuIDBySlug(c.Param("category")), nil)
	}
}

// SectionAccess guards /admin/pages/:slug/section/:id/...: :id is the menu. A section from the URL has to belong
// to that menu, otherwise the right to one menu would open the sections of another.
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

// csrfFor is the CSRF token of a login: derived from the secret session cookie, so it needs no storage and
// nobody who cannot read the cookie can compute it.
func csrfFor(sessionToken string) string {
	m := hmac.New(sha256.New, []byte(sessionToken))
	m.Write([]byte("admin-csrf"))
	return hex.EncodeToString(m.Sum(nil))
}

// AdminCSRF rejects every changing request (POST, PUT, PATCH, DELETE) that does not carry the token of the login:
// in the X-CSRF-TOKEN header (fetch, XHR) or in the _token / csrf_token form field.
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
