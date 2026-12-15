package controller

import (
	"DynamicAdmin/app/helpers"
	"DynamicAdmin/app/models"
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

	cleanName := strings.TrimSuffix(filepath.ToSlash(viewName), ".html")
	section := "front"
	if strings.HasPrefix(cleanName, "admin/") {
		section = "admin"

		// sidebar "Sahifalar": top-level menus with children (analog of $globalmenus in Laravel)
		if _, ok := pageData["globalmenus"]; !ok {
			flat, err := models.GetAllMenus()
			if err != nil {
				log.Printf("RenderPageWithStatus GetAllMenus error: %v", err)
			}
			pageData["globalmenus"] = models.BuildMenuTree(flat)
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
	// partials that live next to the page, e.g. view/admin/pages/menu/component/*.html
	pageComponents, err := filepath.Glob(filepath.Join(filepath.Dir(pageFile), "component", "*.html"))
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	files = append(files, pageComponents...)
	files = append(files, layoutFile, pageFile)

	tmpl, err := template.New("").Funcs(helpers.FuncMap()).ParseFiles(files...)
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
