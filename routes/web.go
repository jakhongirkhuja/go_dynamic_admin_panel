package routes

import (
	indexController "DynamicAdmin/app/controller"
	adminController "DynamicAdmin/app/controller/admin"
	"DynamicAdmin/app/helpers"
	"html/template"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()
	// ClientIP() decides who may open the admin panel, so X-Forwarded-For is trusted only from the proxies
	// listed in TRUSTED_PROXIES (comma separated). Without it the address of the TCP connection is used.
	var proxies []string
	for _, p := range strings.Split(os.Getenv("TRUSTED_PROXIES"), ",") {
		if p = strings.TrimSpace(p); p != "" {
			proxies = append(proxies, p)
		}
	}
	if err := r.SetTrustedProxies(proxies); err != nil {
		log.Fatalf("TRUSTED_PROXIES: %v", err)
	}
	r.Static("/public", "./public")
	r.Static("/storage", "./storage")
	r.SetHTMLTemplate(loadTemplates("view"))

	r.GET("/", indexController.GetIndex)
	r.POST("/forms", adminController.CreateForm) // contact form of the site

	registerAdminRoutes(r)
	registerAdminFallback(r)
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
