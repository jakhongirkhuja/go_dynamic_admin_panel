package routes

import (
	indexController "DynamicAdmin/app/controller"
	"DynamicAdmin/app/helpers"
	"html/template"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()
	r.Static("/public", "./public")
	r.Static("/storage", "./storage")
	r.SetHTMLTemplate(loadTemplates("view"))

	r.GET("/", indexController.GetIndex)

	registerAdminRoutes(r)
	registerAPIRoutes(r)
	return r
}

func loadTemplates(root string) *template.Template {
	tmpl := template.New("").Funcs(helpers.FuncMap())
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.HasSuffix(path, ".html") {
			_, err = tmpl.ParseFiles(path)
			return err
		}
		return nil
	})
	if err != nil {
		panic("Ошибка загрузки HTML-шаблонов: " + err.Error())
	}
	return tmpl
}
