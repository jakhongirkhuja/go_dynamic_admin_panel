package admin

import (
	"DynamicAdmin/app/controller"
	"DynamicAdmin/app/helpers"
	"DynamicAdmin/app/models"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// Content: items of a category taken from the URL (/admin/content/list, /admin/content/country, ...).
// Each category has its own field settings.

const (
	contentIndexPage    = "admin/pages/content/index"
	contentCreatePage   = "admin/pages/content/create"
	contentEditPage     = "admin/pages/content/edit"
	contentSettingsPage = "admin/pages/content/settings"
)

var contentCategoryPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

type contentContext struct {
	Category string
	Base     string // /admin/content/<category>
}

func loadContentContext(c *gin.Context) (contentContext, bool) {
	category := c.Param("category")
	if !contentCategoryPattern.MatchString(category) {
		c.String(http.StatusBadRequest, "Invalid category")
		return contentContext{}, false
	}
	return contentContext{Category: category, Base: "/admin/content/" + category}, true
}

func contentData(ctx contentContext, extra gin.H) gin.H {
	data := gin.H{
		"title":      "Content: " + ctx.Category,
		"Heading":    "Content",
		"globaltype": "content",
		"Category":   ctx.Category,
		"Base":       ctx.Base,
	}
	for k, v := range extra {
		data[k] = v
	}
	return data
}

// ---------- Pages ----------

func IndexContents(c *gin.Context) {
	ctx, ok := loadContentContext(c)
	if !ok {
		return
	}

	search := strings.TrimSpace(c.Query("s"))
	items, err := models.GetContents(ctx.Category, search)
	if err != nil {
		log.Printf("IndexContents error: %v", err)
		controller.RenderPageWithStatus(c, http.StatusInternalServerError, contentIndexPage,
			contentData(ctx, gin.H{"Error": "Failed to load content"}))
		return
	}

	// countries are shown alphabetically
	if ctx.Category == "country" {
		title := func(item models.Content) string {
			return strings.ToLower(fmt.Sprint(helpers.SectionValue(item.Data, "title")))
		}
		slices.SortStableFunc(items, func(a, b models.Content) int { return strings.Compare(title(a), title(b)) })
	}

	controller.RenderPage(c, contentIndexPage, contentData(ctx, gin.H{
		"items":   items,
		"Search":  search,
		"ShowKey": ctx.Category == "list",
	}))
}

func ShowCreateContentForm(c *gin.Context) {
	ctx, ok := loadContentContext(c)
	if !ok {
		return
	}
	item := models.Content{Category: ctx.Category, Status: true, ShowAdmin: true}
	renderContentForm(c, http.StatusOK, contentCreatePage, ctx, item, nil, nil, "")
}

func CreateContent(c *gin.Context) {
	ctx, ok := loadContentContext(c)
	if !ok {
		return
	}

	item := bindContent(c, ctx.Category, 0)
	tr, common := parseContentFields(c, ctx.Category)

	if msg := checkContentKey(ctx.Category, common, 0); msg != "" {
		renderContentForm(c, http.StatusBadRequest, contentCreatePage, ctx, item, tr, common, msg)
		return
	}

	id, err := models.CreateContent(&item, menuData(tr, common))
	if err != nil {
		log.Printf("CreateContent error: %v", err)
		item.ID = 0
		renderContentForm(c, http.StatusInternalServerError, contentCreatePage, ctx, item, tr, common, "Failed to create content")
		return
	}

	ContentImageStore.SaveFormImages(c, id)
	c.Redirect(http.StatusFound, ctx.Base)
}

func ShowEditContentForm(c *gin.Context) {
	ctx, ok := loadContentContext(c)
	if !ok {
		return
	}
	id, ok := parseContentID(c)
	if !ok {
		return
	}

	item, err := models.GetContentByID(ctx.Category, id)
	if err != nil {
		handleContentError(c, "ShowEditContentForm", err)
		return
	}

	tr, common := sectionFieldValues(item.Data)
	renderContentForm(c, http.StatusOK, contentEditPage, ctx, item, tr, common, "")
}

func UpdateContent(c *gin.Context) {
	ctx, ok := loadContentContext(c)
	if !ok {
		return
	}
	id, ok := parseContentID(c)
	if !ok {
		return
	}

	item := bindContent(c, ctx.Category, id)
	tr, common := parseContentFields(c, ctx.Category)

	if msg := checkContentKey(ctx.Category, common, id); msg != "" {
		renderContentForm(c, http.StatusBadRequest, contentEditPage, ctx, item, tr, common, msg)
		return
	}

	if err := models.UpdateContent(&item, menuData(tr, common)); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			handleContentError(c, "UpdateContent", err)
			return
		}
		log.Printf("UpdateContent error: %v", err)
		renderContentForm(c, http.StatusInternalServerError, contentEditPage, ctx, item, tr, common, "Failed to update content")
		return
	}
	c.Redirect(http.StatusFound, ctx.Base)
}

func DeleteContent(c *gin.Context) {
	ctx, ok := loadContentContext(c)
	if !ok {
		return
	}
	id, ok := parseContentID(c)
	if !ok {
		return
	}

	files, err := models.DeleteContent(ctx.Category, id)
	if err != nil {
		handleContentError(c, "DeleteContent", err)
		return
	}
	removeStoredFiles(files)
	c.Redirect(http.StatusFound, ctx.Base)
}

func UpdateContentStatus(c *gin.Context) {
	ctx, ok := loadContentContext(c)
	if !ok {
		return
	}
	id, ok := parseContentID(c)
	if !ok {
		return
	}

	status := parseMenuBool(c.PostForm("status"), false)
	if err := models.UpdateContentStatus(ctx.Category, id, status); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to update status"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": id, "status": status})
}

// ---------- Settings (the fields of one category) ----------

func ContentSettings(c *gin.Context) {
	ctx, ok := loadContentContext(c)
	if !ok {
		return
	}

	rows, err := models.GetContentSettings(ctx.Category)
	if err != nil {
		log.Printf("ContentSettings error: %v", err)
		controller.RenderPageWithStatus(c, http.StatusInternalServerError, contentSettingsPage,
			contentData(ctx, gin.H{"settings": buildContentSettingsPage(ctx, nil), "Error": "Failed to load settings"}))
		return
	}
	controller.RenderPage(c, contentSettingsPage, contentData(ctx, gin.H{"settings": buildContentSettingsPage(ctx, rows)}))
}

func UpdateContentSettings(c *gin.Context) {
	ctx, ok := loadContentContext(c)
	if !ok {
		return
	}
	if err := c.Request.ParseForm(); err != nil {
		c.String(http.StatusBadRequest, "Invalid form")
		return
	}

	items := parseSettingsForm(c)

	seen := map[string]bool{}
	for _, it := range items {
		if seen[it.Key] {
			controller.RenderPageWithStatus(c, http.StatusBadRequest, contentSettingsPage,
				contentData(ctx, gin.H{"settings": buildContentSettingsPage(ctx, items), "Error": "Duplicate key name found: " + it.Key}))
			return
		}
		seen[it.Key] = true
	}

	if err := models.SaveContentSettings(ctx.Category, items); err != nil {
		log.Printf("UpdateContentSettings error: %v", err)
		controller.RenderPageWithStatus(c, http.StatusInternalServerError, contentSettingsPage,
			contentData(ctx, gin.H{"settings": buildContentSettingsPage(ctx, items), "Error": "Failed to save settings"}))
		return
	}
	c.Redirect(http.StatusFound, ctx.Base+"/settings")
}

func buildContentSettingsPage(ctx contentContext, rows []models.MenuSettingInput) menuSettingsPage {
	page := buildMenuSettingsPage(rows)
	page.Title = "Content Settings"
	page.Description = "Fields shown in the create and edit forms of this category."
	page.BackURL = ctx.Base
	page.ActionURL = ctx.Base + "/settings"
	return page
}

// ---------- Form view (data for create.html / edit.html) ----------

type contentFormView struct {
	Action    string
	BackURL   string
	Langs     []menuLangView
	Common    []menuFieldView
	Status    bool
	ShowAdmin bool
}

func renderContentForm(c *gin.Context, status int, page string, ctx contentContext,
	item models.Content, tr map[string]map[string]string, common map[string]string, errMsg string) {

	langs, err := models.GetAllLangs()
	if err != nil {
		log.Printf("renderContentForm langs error: %v", err)
	}
	settings, err := models.GetContentSettings(ctx.Category)
	if err != nil {
		log.Printf("renderContentForm settings error: %v", err)
	}

	form := contentFormView{
		Action:    ctx.Base + "/store",
		BackURL:   ctx.Base,
		Status:    item.Status,
		ShowAdmin: item.ShowAdmin,
	}
	if item.ID > 0 {
		form.Action = fmt.Sprintf("%s/item/%d/update", ctx.Base, item.ID)
	}
	form.Langs, form.Common = buildFieldViews(langs, settings, tr, common)

	files := []mediaFile{}
	if item.ID > 0 {
		images, _ := models.GetContentImages(item.ID)
		for _, img := range images {
			files = append(files, mediaFile{ID: img.ID, Path: img.Image, Main: img.Main})
		}
	}

	data := contentData(ctx, gin.H{"form": form})
	for k, v := range ContentImageStore.MediaData(fmt.Sprintf("%s/item/%d", ctx.Base, item.ID), item.ID, files) {
		if k != "Category" { // the modal's Category key must not replace ours
			data[k] = v
		}
	}
	if errMsg != "" {
		data["Error"] = errMsg
	}
	controller.RenderPageWithStatus(c, status, page, data)
}

// ---------- Helpers ----------

func bindContent(c *gin.Context, category string, id int64) models.Content {
	return models.Content{
		ID:        id,
		Category:  category,
		Status:    parseMenuBool(c.PostForm("status"), false),
		ShowAdmin: parseMenuBool(c.PostForm("show_admin"), false),
	}
}

func parseContentFields(c *gin.Context, category string) (map[string]map[string]string, map[string]string) {
	settings, err := models.GetContentSettings(category)
	if err != nil {
		log.Printf("parseContentFields settings error: %v", err)
	}
	return parseFields(c, settings)
}

// checkContentKey: in the "list" category every item needs its own "key" (a non-translatable field).
func checkContentKey(category string, common map[string]string, id int64) string {
	if category != "list" {
		return ""
	}
	key := strings.TrimSpace(common["key"])
	if key == "" {
		return "Content key not exists"
	}
	exists, err := models.ContentKeyExists(category, key, id)
	if err != nil {
		log.Printf("checkContentKey error: %v", err)
		return "Failed to check the key"
	}
	if exists {
		return "Content key already exists"
	}
	return ""
}

func parseContentID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.String(http.StatusBadRequest, "Invalid ID")
		return 0, false
	}
	return id, true
}

func handleContentError(c *gin.Context, where string, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		c.String(http.StatusNotFound, "Content not found")
		return
	}
	log.Printf("%s error: %v", where, err)
	c.String(http.StatusInternalServerError, "Something went wrong")
}
