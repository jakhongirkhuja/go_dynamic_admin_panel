package controller

import (
	"DynamicAdmin/app/helpers"
	"DynamicAdmin/app/models"
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

func RenderPage(c *gin.Context, viewName string, pageData gin.H) {
	RenderPageWithStatus(c, http.StatusOK, viewName, pageData)
}

func RenderPageWithStatus(c *gin.Context, status int, viewName string, pageData gin.H) {
	if pageData == nil {
		pageData = gin.H{}
	}

	if _, ok := pageData["title"]; !ok {
		pageData["title"] = "Новостной портал"
	}
	pageData["SiteName"] = "Новостной портал"
	pageData["CurrentPath"] = c.Request.URL.Path

	langs, err := models.GetAllLangs()
	if err != nil {
		log.Printf("RenderPageWithStatus GetAllLangs error: %v", err)
		langs = []models.Lang{}
	}
	if _, ok := pageData["languages"]; !ok {
		pageData["languages"] = langs
	}

	locale := helpers.NormalizeAdminLocale(c.GetString("admin_locale"))
	pageData["lang"] = locale
	pageData["current_lang_label"] = helpers.AdminLocaleLabel(locale)
	pageData["adminLanguages"] = helpers.AdminLanguages
	pageData["theme"] = "light"
	if theme, err := c.Cookie("admin_theme"); err == nil && theme == "dark" {
		pageData["theme"] = "dark"
	}
	isAdmin := true
	var rolePerms map[int64]models.Permission
	if au, ok := c.Get("auth_user"); ok {
		if su, ok := au.(models.SessionUser); ok {
			pageData["user"] = gin.H{"Name": su.Name, "Active": su.Status}
			pageData["csrf_token"] = c.GetString("csrf_token")
			isAdmin = su.IsAdmin()
			if !isAdmin {
				var err error
				if rolePerms, err = models.GetRolePermissions(su.RoleID); err != nil {
					log.Printf("RenderPageWithStatus GetRolePermissions error: %v", err)
					rolePerms = map[int64]models.Permission{}
				}
			}
		}
	}
	pageData["isAdmin"] = isAdmin
	if _, ok := pageData["can"]; !ok {
		if p, ok := c.Get("can"); ok {
			pageData["can"] = p
		} else {
			pageData["can"] = models.Permission{Read: true, Create: true, Update: true, Delete: true}
		}
	}
	pageData["admin_messages_json"] = helpers.WidgetMessagesJSON(locale)
	if raw, ok := pageData["MediaConfig"].(string); ok {
		pageData["MediaConfig"] = withMediaMessages(raw, locale)
	}

	cleanName := strings.TrimSuffix(filepath.ToSlash(viewName), ".html")
	section := "front"
	if strings.HasPrefix(cleanName, "admin/") {
		section = "admin"

		if _, ok := pageData["globalmenus"]; !ok {
			flat, err := models.GetAllMenus()
			if err != nil {
				log.Printf("RenderPageWithStatus GetAllMenus error: %v", err)
			}
			tree := models.BuildMenuTree(flat)
			if !isAdmin {
				tree = models.FilterMenusByRead(tree, rolePerms)
			}
			pageData["globalmenus"] = tree
		}
	}

	layoutName := section + "/layouts/app"
	layoutFile := filepath.Join("view", section, "layouts", "app.html")
	componentGlob := filepath.Join("view", section, "components", "*.html")
	pageFile := filepath.Join("view", filepath.FromSlash(cleanName)+".html")

	files, err := filepath.Glob(componentGlob)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	pageComponents, err := filepath.Glob(filepath.Join(filepath.Dir(pageFile), "component", "*.html"))
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	files = append(files, pageComponents...)
	files = append(files, layoutFile, pageFile)

	tmpl, err := template.New("").Funcs(helpers.FuncMap()).Funcs(template.FuncMap{
		"t": func(key string) string { return helpers.T(locale, key) },
	}).ParseFiles(files...)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	c.Status(status)
	c.Header("Content-Type", "text/html; charset=utf-8")

	if err := tmpl.ExecuteTemplate(c.Writer, layoutName, pageData); err != nil {
		log.Printf("template execute error (%s): %v", layoutName, err)
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
}

func withMediaMessages(raw, locale string) string {
	cfg := map[string]any{}
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return raw
	}
	cfg["messages"] = helpers.MediaMessages(locale)
	out, err := json.Marshal(cfg)
	if err != nil {
		return raw
	}
	return string(out)
}
