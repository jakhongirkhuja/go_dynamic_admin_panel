package middleware

import (
	"DynamicAdmin/app/controller"
	"fmt"
	"log"
	"net/http"
	"runtime/debug"
	"strings"

	"github.com/gin-gonic/gin"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("PANIC recovered on %s %s: %v\n%s", c.Request.Method, c.Request.URL.Path, rec, debug.Stack())
				if c.Writer.Written() {
					return
				}
				renderErrorPage(c, http.StatusInternalServerError, fmt.Sprintf("Internal server error: %v", rec))
				c.Abort()
			}
		}()

		c.Next()

		if c.Writer.Written() || len(c.Errors) == 0 {
			return
		}

		lastErr := c.Errors.Last()
		status := c.Writer.Status()
		if status < 400 {
			status = http.StatusInternalServerError
		}

		log.Printf("Request error (%d) on %s %s: %v", status, c.Request.Method, c.Request.URL.Path, lastErr.Err)
		renderErrorPage(c, status, lastErr.Error())
	}
}

func NotFoundHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		renderErrorPage(c, http.StatusNotFound, "The page you requested could not be found.")
	}
}

func renderErrorPage(c *gin.Context, status int, message string) {
	statusText := http.StatusText(status)
	if statusText == "" {
		statusText = "Error"
	}

	if !strings.HasPrefix(c.Request.URL.Path, "/admin") {
		// the site has no error template yet
		c.String(status, "%d %s", status, statusText)
		return
	}
	viewName := "admin/error/error"

	controller.RenderPageWithStatus(c, status, viewName, gin.H{
		"title":      fmt.Sprintf("%d %s", status, statusText),
		"StatusCode": status,
		"StatusText": statusText,
		"Error":      message,
	})
}
