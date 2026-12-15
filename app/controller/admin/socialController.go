package admin

import (
	"DynamicAdmin/app/controller"
	"DynamicAdmin/app/models"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	socialsBasePath  = "/admin/social-links"
	socialIndexPage  = "admin/pages/social_links/index"
	socialCreatePage = "admin/pages/social_links/create"
	socialEditPage   = "admin/pages/social_links/edit"
	socialURLRegexp  = `^(https?://)?(www\.)?([a-zA-Z0-9-]+\.)+[a-zA-Z]{2,}(/.*)?$`
)

var socialURLPattern = regexp.MustCompile(socialURLRegexp)

func IndexSocials(c *gin.Context) {
	links, err := models.GetAllSocials()
	if err != nil {
		log.Printf("IndexSocials error: %v", err)
		controller.RenderPageWithStatus(c, http.StatusInternalServerError, socialIndexPage, gin.H{
			"title":      "Социальные сети",
			"Heading":    "Социальные сети",
			"globaltype": "social",
			"Error":      "Failed to load social links",
		})
		return
	}

	controller.RenderPage(c, socialIndexPage, gin.H{
		"title":      "Социальные сети",
		"Heading":    "Социальные сети",
		"globaltype": "social",
		"links":      links,
	})
}

func ShowCreateSocialForm(c *gin.Context) {
	renderSocialForm(c, http.StatusOK, socialCreatePage, models.Social{Status: true}, "")
}

func CreateSocial(c *gin.Context) {
	social := bindSocial(c, 0)
	if msg := validateSocial(social); msg != "" {
		renderSocialForm(c, http.StatusBadRequest, socialCreatePage, social, msg)
		return
	}

	if _, err := models.CreateSocial(&social); err != nil {
		log.Printf("CreateSocial error: %v", err)
		renderSocialForm(c, http.StatusInternalServerError, socialCreatePage, social, "Failed to create social link")
		return
	}
	c.Redirect(http.StatusFound, socialsBasePath)
}

func ShowEditSocialForm(c *gin.Context) {
	id, ok := parseSocialID(c)
	if !ok {
		return
	}

	social, err := models.GetSocialByID(id)
	if err != nil {
		handleSocialError(c, "ShowEditSocialForm", err)
		return
	}
	renderSocialForm(c, http.StatusOK, socialEditPage, social, "")
}

func UpdateSocial(c *gin.Context) {
	id, ok := parseSocialID(c)
	if !ok {
		return
	}

	social := bindSocial(c, id)
	if msg := validateSocial(social); msg != "" {
		renderSocialForm(c, http.StatusBadRequest, socialEditPage, social, msg)
		return
	}

	if err := models.UpdateSocial(&social); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			handleSocialError(c, "UpdateSocial", err)
			return
		}
		log.Printf("UpdateSocial error: %v", err)
		renderSocialForm(c, http.StatusInternalServerError, socialEditPage, social, "Failed to update social link")
		return
	}
	c.Redirect(http.StatusFound, socialsBasePath)
}

func DeleteSocial(c *gin.Context) {
	id, ok := parseSocialID(c)
	if !ok {
		return
	}

	if err := models.DeleteSocial(id); err != nil {
		handleSocialError(c, "DeleteSocial", err)
		return
	}
	c.Redirect(http.StatusFound, socialsBasePath)
}

// UpdateSocialStatus is called by the switch on the list page.
func UpdateSocialStatus(c *gin.Context) {
	id, ok := parseSocialID(c)
	if !ok {
		return
	}

	status := parseMenuBool(c.PostForm("status"), false)
	if err := models.UpdateSocialStatus(id, status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Social link not found"})
			return
		}
		log.Printf("UpdateSocialStatus error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to update status"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "id": id, "status": status})
}

// ---------- Helpers ----------

func renderSocialForm(c *gin.Context, status int, page string, social models.Social, errMsg string) {
	action := socialsBasePath
	if social.ID > 0 {
		action = socialsBasePath + "/" + strconv.FormatInt(social.ID, 10) + "/update"
	}

	data := gin.H{
		"title":      "Социальные сети",
		"Heading":    "Социальные сети",
		"globaltype": "social",
		"Action":     action,
		"BackURL":    socialsBasePath,
		"Social":     social,
	}
	if errMsg != "" {
		data["Error"] = errMsg
	}
	controller.RenderPageWithStatus(c, status, page, data)
}

func bindSocial(c *gin.Context, id int64) models.Social {
	return models.Social{
		ID:          id,
		Name:        strings.TrimSpace(c.PostForm("name")),
		Icon:        strings.TrimSpace(c.PostForm("icon")),
		URL:         strings.TrimSpace(c.PostForm("url")),
		Description: strings.TrimSpace(c.PostForm("description")),
		Status:      parseMenuBool(c.PostForm("status"), false),
	}
}

// validateSocial returns an error message, or "" when the form is valid (same rules as the Laravel request).
func validateSocial(s models.Social) string {
	switch {
	case s.Name == "":
		return "Имя обязательно"
	case len(s.Name) > 255 || len(s.Icon) > 255:
		return "Имя и иконка не длиннее 255 символов"
	case s.URL == "":
		return "URL обязателен"
	case len(s.URL) > 500 || !socialURLPattern.MatchString(s.URL):
		return "Неверный формат поля URL"
	case s.Description == "":
		return "Описание обязательно"
	}
	return ""
}

func parseSocialID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.String(http.StatusBadRequest, "Invalid ID")
		return 0, false
	}
	return id, true
}

func handleSocialError(c *gin.Context, where string, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		c.String(http.StatusNotFound, "Social link not found")
		return
	}
	log.Printf("%s error: %v", where, err)
	c.String(http.StatusInternalServerError, "Something went wrong")
}
