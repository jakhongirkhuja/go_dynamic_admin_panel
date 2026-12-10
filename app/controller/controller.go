package controller

import (
	"html/template"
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

	cleanName := strings.TrimSuffix(filepath.ToSlash(viewName), ".html")
	section := "front"
	if strings.HasPrefix(cleanName, "admin/") {
		section = "admin"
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
	files = append(files, layoutFile, pageFile)

	tmpl, err := template.ParseFiles(files...)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	c.Status(status)
	c.Header("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(c.Writer, layoutName, pageData); err != nil {
		c.String(http.StatusInternalServerError, err.Error())
	}
}
