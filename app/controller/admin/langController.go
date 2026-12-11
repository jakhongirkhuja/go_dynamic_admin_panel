package admin

import (
	"DynamicAdmin/app/controller"
	"DynamicAdmin/app/models"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

const langsBasePath = "/admin/langs"

func IndexLangs(c *gin.Context) {
	langs, err := models.GetAllLangs()
	if err != nil {
		log.Printf("IndexLangs error: %v", err)
		controller.RenderPageWithStatus(c, http.StatusInternalServerError, "admin/pages/langs/index", gin.H{
			"title":      "Ошибка",
			"Heading":    "Языки",
			"globaltype": "langs",
			"Error":      "Failed to load languages",
		})
		return
	}

	controller.RenderPage(c, "admin/pages/langs/index", gin.H{
		"title":      "Языки",
		"Heading":    "Языки",
		"globaltype": "langs",
		"Langs":      langs,
	})
}

func ShowLang(c *gin.Context) {
	id, ok := parseLangID(c, "id")
	if !ok {
		return
	}

	lang, err := models.GetLangByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			controller.RenderPageWithStatus(c, http.StatusNotFound, "admin/pages/langs/index", gin.H{
				"title":      "Not Found",
				"Heading":    "Языки",
				"globaltype": "langs",
				"Error":      "Language not found",
			})
			return
		}
		log.Printf("ShowLang error: %v", err)
		controller.RenderPageWithStatus(c, http.StatusInternalServerError, "admin/pages/langs/index", gin.H{
			"title":      "Error",
			"Heading":    "Языки",
			"globaltype": "langs",
			"Error":      "Failed to load language",
		})
		return
	}

	controller.RenderPage(c, "admin/pages/langs/show", gin.H{
		"title":      lang.Name,
		"Heading":    lang.Name,
		"globaltype": "langs",
		"Lang":       lang,
	})
}

func ShowCreateLangForm(c *gin.Context) {
	controller.RenderPage(c, "admin/pages/langs/create", gin.H{
		"title":      "Create Language",
		"Heading":    "Create Language",
		"globaltype": "langs",
		"Action":     langsBasePath,
		"Lang": models.Lang{
			Status:    true,
			SortOrder: 0,
		},
	})
}

func CreateLang(c *gin.Context) {
	lang := bindLangForm(c, 0)

	if lang.Code == "" || lang.Name == "" {
		controller.RenderPageWithStatus(c, http.StatusBadRequest, "admin/pages/langs/create", gin.H{
			"title":      "Create Language",
			"Heading":    "Create Language",
			"globaltype": "langs",
			"Action":     langsBasePath,
			"Lang":       lang,
			"Error":      "Code and name are required",
		})
		return
	}

	if _, err := models.CreateLang(&lang); err != nil {
		log.Printf("CreateLang error: %v", err)
		controller.RenderPageWithStatus(c, http.StatusInternalServerError, "admin/pages/langs/create", gin.H{
			"title":      "Create Language",
			"Heading":    "Create Language",
			"globaltype": "langs",
			"Action":     langsBasePath,
			"Lang":       lang,
			"Error":      "Failed to create language",
		})
		return
	}

	c.Redirect(http.StatusFound, langsBasePath)
}

func ShowEditLangForm(c *gin.Context) {
	id, ok := parseLangID(c, "id")
	if !ok {
		return
	}

	lang, err := models.GetLangByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			controller.RenderPageWithStatus(c, http.StatusNotFound, "admin/pages/langs/index", gin.H{
				"title":      "Not Found",
				"Heading":    "Языки",
				"globaltype": "langs",
				"Error":      "Language not found",
			})
			return
		}
		log.Printf("ShowEditLangForm error: %v", err)
		controller.RenderPageWithStatus(c, http.StatusInternalServerError, "admin/pages/langs/index", gin.H{
			"title":      "Error",
			"Heading":    "Языки",
			"globaltype": "langs",
			"Error":      "Failed to load language",
		})
		return
	}

	controller.RenderPage(c, "admin/pages/langs/edit", gin.H{
		"title":      "Edit Language",
		"Heading":    "Edit Language",
		"globaltype": "langs",
		"Action":     langsBasePath + "/" + strconv.FormatInt(lang.ID, 10) + "/update",
		"Lang":       lang,
	})
}

func UpdateLang(c *gin.Context) {
	id, ok := parseLangID(c, "id")
	if !ok {
		return
	}

	lang := bindLangForm(c, id)
	actionURL := langsBasePath + "/" + strconv.FormatInt(id, 10) + "/update"

	if lang.Code == "" || lang.Name == "" {
		controller.RenderPageWithStatus(c, http.StatusBadRequest, "admin/pages/langs/edit", gin.H{
			"title":      "Edit Language",
			"Heading":    "Edit Language",
			"globaltype": "langs",
			"Action":     actionURL,
			"Lang":       lang,
			"Error":      "Code and name are required",
		})
		return
	}

	if err := models.UpdateLang(&lang); err != nil {
		status := http.StatusInternalServerError
		msg := "Failed to update language"
		if errors.Is(err, sql.ErrNoRows) {
			status = http.StatusNotFound
			msg = "Language not found"
		} else {
			log.Printf("UpdateLang error: %v", err)
		}
		controller.RenderPageWithStatus(c, status, "admin/pages/langs/edit", gin.H{
			"title":      "Edit Language",
			"Heading":    "Edit Language",
			"globaltype": "langs",
			"Action":     actionURL,
			"Lang":       lang,
			"Error":      msg,
		})
		return
	}

	c.Redirect(http.StatusFound, langsBasePath)
}

func DeleteLang(c *gin.Context) {
	id, ok := parseLangID(c, "id")
	if !ok {
		return
	}

	if err := models.DeleteLang(id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			controller.RenderPageWithStatus(c, http.StatusNotFound, "admin/pages/langs/index", gin.H{
				"title":      "Not Found",
				"Heading":    "Языки",
				"globaltype": "langs",
				"Error":      "Language not found",
			})
			return
		}
		log.Printf("DeleteLang error: %v", err)
		controller.RenderPageWithStatus(c, http.StatusInternalServerError, "admin/pages/langs/index", gin.H{
			"title":      "Error",
			"Heading":    "Языки",
			"globaltype": "langs",
			"Error":      "Failed to delete language",
		})
		return
	}

	c.Redirect(http.StatusFound, langsBasePath)
}

func ToggleLangStatus(c *gin.Context) {
	id, ok := parseLangID(c, "id")
	if !ok {
		return
	}

	newStatus, err := models.ToggleLangStatus(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"message": "Language not found."})
			return
		}
		log.Printf("ToggleLangStatus error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to update language status"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  newStatus,
		"message": "Language status updated successfully",
	})
}

func bindLangForm(c *gin.Context, id int64) models.Lang {
	sortOrder, _ := strconv.ParseInt(strings.TrimSpace(c.PostForm("sort_order")), 10, 64)
	if sortOrder < 0 {
		sortOrder = 0
	}

	status := true
	if rawStatus := strings.TrimSpace(c.PostForm("status")); rawStatus != "" {
		switch strings.ToLower(rawStatus) {
		case "1", "true", "on", "yes":
			status = true
		case "0", "false", "off", "no":
			status = false
		}
	}

	isDefault := false
	switch strings.ToLower(strings.TrimSpace(c.PostForm("is_default"))) {
	case "1", "true", "on", "yes":
		isDefault = true
	}

	return models.Lang{
		ID:        id,
		Code:      strings.TrimSpace(c.PostForm("code")),
		Name:      strings.TrimSpace(c.PostForm("name")),
		ShortName: strings.TrimSpace(c.PostForm("short_name")),
		Locale:    strings.TrimSpace(c.PostForm("locale")),
		FlagIcon:  strings.TrimSpace(c.PostForm("flag_icon")),
		IsDefault: isDefault,
		Status:    status,
		SortOrder: sortOrder,
	}
}

func parseLangID(c *gin.Context, param string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(param), 10, 64)
	if err != nil || id <= 0 {
		controller.RenderPageWithStatus(c, http.StatusBadRequest, "admin/pages/langs/index", gin.H{
			"title":      "Invalid Request",
			"Heading":    "Языки",
			"globaltype": "langs",
			"Error":      "Invalid ID",
		})
		return 0, false
	}
	return id, true
}
