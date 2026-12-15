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
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	sectionIndexPage    = "admin/pages/section/index"
	sectionCreatePage   = "admin/pages/section/create"
	sectionEditPage     = "admin/pages/section/edit"
	sectionSettingsPage = "admin/pages/section/settings"
)

// ---------- Context: the menu (page) the sections belong to ----------

type sectionContext struct {
	Menu models.Menu
	Slug string // page slug from the URL
	Base string // /admin/pages/<slug>/section/<id>
}

func loadSectionContext(c *gin.Context) (sectionContext, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.String(http.StatusBadRequest, "Invalid menu ID")
		return sectionContext{}, false
	}

	menu, err := models.GetMenuByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.String(http.StatusNotFound, "Menu not found")
		} else {
			log.Printf("loadSectionContext error: %v", err)
			c.String(http.StatusInternalServerError, "Failed to load menu")
		}
		return sectionContext{}, false
	}

	slug := c.Param("slug")
	return sectionContext{
		Menu: menu,
		Slug: slug,
		Base: fmt.Sprintf("/admin/pages/%s/section/%d", slug, id),
	}, true
}

func parseSectionID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("section_id"), 10, 64)
	if err != nil || id <= 0 {
		c.String(http.StatusBadRequest, "Invalid section ID")
		return 0, false
	}
	return id, true
}

// ---------- Pages ----------

func IndexSections(c *gin.Context) {
	ctx, ok := loadSectionContext(c)
	if !ok {
		return
	}

	sections, err := models.GetPageSections(ctx.Menu.ID)
	if err != nil {
		log.Printf("IndexSections error: %v", err)
	}

	controller.RenderPage(c, sectionIndexPage, gin.H{
		"title":      "Sections",
		"Heading":    "Sections",
		"globaltype": "section",
		"menu":       ctx.Menu,
		"Base":       ctx.Base,
		"sections":   sections,
	})
}

func ShowCreateSectionForm(c *gin.Context) {
	ctx, ok := loadSectionContext(c)
	if !ok {
		return
	}

	section := models.PageSection{MenuID: ctx.Menu.ID, Status: true, PublishAt: time.Now()}
	renderSectionForm(c, http.StatusOK, sectionCreatePage, ctx, section, nil, nil, "")
}

func CreateSection(c *gin.Context) {
	ctx, ok := loadSectionContext(c)
	if !ok {
		return
	}

	section := bindSection(c, ctx.Menu.ID, 0)
	tr, common := parseSectionFields(c, ctx.Menu.ID)

	data := menuData(tr, common)
	data["relations"] = parseSectionRelations(c, ctx.Menu.ID)

	id, err := models.CreatePageSection(&section, data)
	if err != nil {
		log.Printf("CreateSection error: %v", err)
		renderSectionForm(c, http.StatusInternalServerError, sectionCreatePage, ctx, section, tr, common, "Failed to create section")
		return
	}

	SectionImageStore.SaveFormImages(c, id)
	c.Redirect(http.StatusFound, ctx.Base+"/items")
}

func ShowEditSectionForm(c *gin.Context) {
	ctx, ok := loadSectionContext(c)
	if !ok {
		return
	}
	id, ok := parseSectionID(c)
	if !ok {
		return
	}

	section, err := models.GetPageSectionByID(id)
	if err != nil {
		handleSectionLoadError(c, "ShowEditSectionForm", err)
		return
	}

	tr, common := sectionFieldValues(section.Data)
	renderSectionForm(c, http.StatusOK, sectionEditPage, ctx, section, tr, common, "")
}

func UpdateSection(c *gin.Context) {
	ctx, ok := loadSectionContext(c)
	if !ok {
		return
	}
	id, ok := parseSectionID(c)
	if !ok {
		return
	}

	section := bindSection(c, ctx.Menu.ID, id)
	tr, common := parseSectionFields(c, ctx.Menu.ID)

	data := menuData(tr, common)
	data["relations"] = parseSectionRelations(c, ctx.Menu.ID)

	if err := models.UpdatePageSection(&section, data); err != nil {
		msg := "Failed to update section"
		status := http.StatusInternalServerError
		if errors.Is(err, sql.ErrNoRows) {
			msg, status = "Section not found", http.StatusNotFound
		} else {
			log.Printf("UpdateSection error: %v", err)
		}
		renderSectionForm(c, status, sectionEditPage, ctx, section, tr, common, msg)
		return
	}

	if mainID, _ := strconv.ParseInt(c.PostForm("main_image_input"), 10, 64); mainID > 0 {
		_ = models.SetMainPageSectionImage(id, mainID)
	}
	c.Redirect(http.StatusFound, ctx.Base+"/items")
}

func DeleteSection(c *gin.Context) {
	ctx, ok := loadSectionContext(c)
	if !ok {
		return
	}
	id, ok := parseSectionID(c)
	if !ok {
		return
	}

	files, err := models.DeletePageSection(id)
	if err != nil {
		handleSectionLoadError(c, "DeleteSection", err)
		return
	}
	removeStoredFiles(files)
	c.Redirect(http.StatusFound, ctx.Base+"/items")
}

// ---------- AJAX: status / sort ----------

func UpdateSectionStatus(c *gin.Context) {
	id, ok := parseSectionID(c)
	if !ok {
		return
	}

	status := parseMenuBool(c.PostForm("status"), false)
	if err := models.UpdatePageSectionStatus(id, status); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to update status"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": id, "status": status})
}

func UpdateSectionSort(c *gin.Context) {
	id, ok := parseSectionID(c)
	if !ok {
		return
	}

	sortOrder, err := strconv.ParseInt(strings.TrimSpace(c.PostForm("sort_order")), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid sort_order"})
		return
	}
	if err := models.UpdatePageSectionSortOrder(id, sortOrder); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to update sort order"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": id, "sort_order": sortOrder})
}

// ---------- Settings (the form fields of this page) ----------

func SectionSettings(c *gin.Context) {
	ctx, ok := loadSectionContext(c)
	if !ok {
		return
	}

	rows, err := models.GetPageSectionSettings(ctx.Menu.ID)
	if err != nil {
		log.Printf("SectionSettings error: %v", err)
		controller.RenderPageWithStatus(c, http.StatusInternalServerError, sectionSettingsPage, gin.H{
			"title":      "Section Settings",
			"Heading":    "Section Settings",
			"globaltype": "section",
			"settings":   buildSectionSettingsPage(ctx, nil),
			"Error":      "Failed to load settings",
		})
		return
	}

	controller.RenderPageWithStatus(c, http.StatusOK, sectionSettingsPage, gin.H{
		"title":      "Section Settings",
		"Heading":    "Section Settings",
		"globaltype": "section",
		"settings":   buildSectionSettingsPage(ctx, rows),
	})
}

func UpdateSectionSettings(c *gin.Context) {
	ctx, ok := loadSectionContext(c)
	if !ok {
		return
	}
	if err := c.Request.ParseForm(); err != nil {
		c.String(http.StatusBadRequest, "Invalid form")
		return
	}

	items := parseSettingsForm(c)

	// keys must be unique inside one page
	seen := map[string]bool{}
	for _, it := range items {
		if seen[it.Key] {
			controller.RenderPageWithStatus(c, http.StatusBadRequest, sectionSettingsPage, gin.H{
				"title":      "Section Settings",
				"Heading":    "Section Settings",
				"globaltype": "section",
				"settings":   buildSectionSettingsPage(ctx, items),
				"Error":      "Duplicate key name found: " + it.Key,
			})
			return
		}
		seen[it.Key] = true
	}

	if err := models.SavePageSectionSettings(ctx.Menu.ID, items); err != nil {
		log.Printf("UpdateSectionSettings error: %v", err)
		controller.RenderPageWithStatus(c, http.StatusInternalServerError, sectionSettingsPage, gin.H{
			"title":      "Section Settings",
			"Heading":    "Section Settings",
			"globaltype": "section",
			"settings":   buildSectionSettingsPage(ctx, items),
			"Error":      "Failed to save settings",
		})
		return
	}
	c.Redirect(http.StatusFound, ctx.Base+"/settings")
}

func buildSectionSettingsPage(ctx sectionContext, rows []models.MenuSettingInput) menuSettingsPage {
	page := buildMenuSettingsPage(rows) // same field list as the menu settings page
	page.Title = "Section Settings"
	page.Description = "Fields shown in the section create and edit forms."
	page.BackURL = ctx.Base + "/items"
	page.ActionURL = ctx.Base + "/settings"

	// every field can become a relation to another page's sections
	menus := relationMenuOptions(ctx.Menu.ID)
	for i := range page.Fields {
		page.Fields[i].Menus = menus
	}
	page.TemplateField.Menus = menus
	return page
}

// ---------- Form view (data for create.html / edit.html) ----------

type sectionFormView struct {
	Action    string
	BackURL   string
	IsEdit    bool
	Langs     []menuLangView
	Relations []sectionRelationView // fields of type "relation"
	Common    []menuFieldView
	Slug      string
	PublishAt string
	Status    bool
	AutoSlug  bool
}

func renderSectionForm(c *gin.Context, status int, page string, ctx sectionContext,
	section models.PageSection, tr map[string]map[string]string, common map[string]string, errMsg string) {

	isEdit := section.ID > 0

	action := ctx.Base + "/store"
	if isEdit {
		action = fmt.Sprintf("%s/item/%d/update", ctx.Base, section.ID)
	}

	langs, err := models.GetAllLangs()
	if err != nil {
		log.Printf("renderSectionForm langs error: %v", err)
	}
	settings, err := models.GetPageSectionSettings(ctx.Menu.ID)
	if err != nil {
		log.Printf("renderSectionForm settings error: %v", err)
	}

	form := sectionFormView{
		Action:    action,
		BackURL:   ctx.Base + "/items",
		IsEdit:    isEdit,
		Slug:      section.Slug,
		PublishAt: section.PublishAt.Format("2006-01-02"),
		Status:    section.Status,
		AutoSlug:  section.Slug == "", // fill from the title only while no slug exists
	}

	for _, l := range langs {
		lv := menuLangView{Code: l.Code, Name: l.Name, Flag: l.FlagIcon}
		for _, s := range settings {
			if s.IsTranslatable && s.Type != "relation" {
				lv.Fields = append(lv.Fields, menuFieldView{
					Label: s.Label, Name: translatedFieldName(l.Code, s.Key),
					Type: s.Type, Options: s.Options, Value: tr[l.Code][s.Key],
				})
			}
		}
		form.Langs = append(form.Langs, lv)
	}
	for _, s := range settings {
		if !s.IsTranslatable && s.Type != "relation" {
			form.Common = append(form.Common, menuFieldView{
				Label: s.Label, Name: s.Key, Type: s.Type, Options: s.Options, Value: common[s.Key],
			})
		}
	}

	form.Relations = buildRelationViews(settings, section.Data)

	images := []models.PageSectionImage{}
	if isEdit {
		images, _ = models.GetPageSectionImages(section.ID)
	}

	data := gin.H{
		"title":      "Section",
		"Heading":    "Section",
		"globaltype": "section",
		"menu":       ctx.Menu,
		"Base":       ctx.Base,
		"form":       form,
	}
	if errMsg != "" {
		data["Error"] = errMsg
	}
	files := []mediaFile{}
	for _, img := range images {
		files = append(files, mediaFile{ID: img.ID, Path: img.Image, Main: img.Main})
	}
	for k, v := range SectionImageStore.MediaData(fmt.Sprintf("%s/item/%d", ctx.Base, section.ID), section.ID, files) {
		data[k] = v
	}
	controller.RenderPageWithStatus(c, status, page, data)
}

// sectionFieldValues reads translation.<locale>.<key> and the root-level common values from section.data.
func sectionFieldValues(data map[string]any) (map[string]map[string]string, map[string]string) {
	tr := map[string]map[string]string{}
	common := map[string]string{}

	for key, val := range data {
		if key == "relations" {
			continue // handled by buildRelationViews
		}
		if key != "translation" {
			common[key] = fmt.Sprint(val)
			continue
		}
		locales, _ := val.(map[string]any)
		for locale, fields := range locales {
			tr[locale] = map[string]string{}
			fieldMap, _ := fields.(map[string]any)
			for k, v := range fieldMap {
				tr[locale][k] = fmt.Sprint(v)
			}
		}
	}
	return tr, common
}

// parseSectionFields reads translations[<locale>][<key>] and the common fields defined in the page settings.
func parseSectionFields(c *gin.Context, menuID int64) (map[string]map[string]string, map[string]string) {
	tr := map[string]map[string]string{}
	common := map[string]string{}

	langs, err := models.GetAllLangs()
	if err != nil {
		log.Printf("parseSectionFields langs error: %v", err)
	}
	settings, err := models.GetPageSectionSettings(menuID)
	if err != nil {
		log.Printf("parseSectionFields settings error: %v", err)
	}

	for _, s := range settings {
		if s.Type == "relation" {
			continue // relation fields are read by parseSectionRelations
		}
		if !s.IsTranslatable {
			common[s.Key] = c.PostForm(s.Key)
			continue
		}
		for _, l := range langs {
			if tr[l.Code] == nil {
				tr[l.Code] = map[string]string{}
			}
			tr[l.Code][s.Key] = c.PostForm(translatedFieldName(l.Code, s.Key))
		}
	}
	return tr, common
}

func bindSection(c *gin.Context, menuID, id int64) models.PageSection {
	return models.PageSection{
		ID:        id,
		MenuID:    menuID,
		Slug:      strings.TrimSpace(c.PostForm("slug")),
		Status:    parseMenuBool(c.PostForm("status"), false),
		PublishAt: parsePublishAt(c.PostForm("publish_at")),
	}
}

func parsePublishAt(raw string) time.Time {
	raw = strings.TrimSpace(raw)
	for _, layout := range []string{"2006-01-02T15:04", "2006-01-02 15:04:05", "2006-01-02"} {
		if t, err := time.ParseInLocation(layout, raw, time.Local); err == nil {
			return t
		}
	}
	return time.Now()
}

func handleSectionLoadError(c *gin.Context, where string, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		c.String(http.StatusNotFound, "Section not found")
		return
	}
	log.Printf("%s error: %v", where, err)
	c.String(http.StatusInternalServerError, "Something went wrong")
}

// ---------- Relation fields (setting type "relation": points at the sections of another page menu) ----------

type sectionRelationChoice struct {
	ID       int64
	Title    string
	Selected bool
}

type sectionRelationView struct {
	Label    string
	Key      string
	Multiple bool  // selection_type "multiple": nothing to pick, the whole menu is linked
	MenuID   int64 // the related menu
	Choices  []sectionRelationChoice
}

// buildRelationViews makes one view per "relation" setting; selected values come from section.data.relations.<key>.id.
func buildRelationViews(settings []models.MenuSettingInput, data map[string]any) []sectionRelationView {
	saved, _ := data["relations"].(map[string]any)

	views := []sectionRelationView{}
	for _, s := range settings {
		if s.Type != "relation" {
			continue
		}
		v := sectionRelationView{Label: s.Label, Key: s.Key, Multiple: s.SelectionType == "multiple"}

		menuID, err := models.GetMenuIDBySlug(s.Relation)
		if err != nil {
			log.Printf("relation %q: menu %q not found: %v", s.Key, s.Relation, err)
			views = append(views, v)
			continue
		}
		v.MenuID = menuID

		if !v.Multiple {
			picked := map[int64]bool{}
			entry, _ := saved[s.Key].(map[string]any)
			ids, _ := entry["id"].([]any)
			for _, raw := range ids {
				if f, ok := raw.(float64); ok {
					picked[int64(f)] = true
				}
			}

			sections, err := models.GetPageSections(menuID)
			if err != nil {
				log.Printf("relation %q sections error: %v", s.Key, err)
			}
			for _, sec := range sections {
				title := fmt.Sprint(helpers.SectionValue(sec.Data, "title"))
				if title == "" || title == "<nil>" {
					title = fmt.Sprintf("#%d", sec.ID)
				}
				v.Choices = append(v.Choices, sectionRelationChoice{ID: sec.ID, Title: title, Selected: picked[sec.ID]})
			}
		}
		views = append(views, v)
	}
	return views
}

// parseSectionRelations reads relations[<key>][id][] for every "relation" setting.
// Stored as {"<key>": {"table": "menu", "id": [..]}} or, for "multiple", {"table": "menu", "menu_id": N}.
func parseSectionRelations(c *gin.Context, menuID int64) map[string]any {
	out := map[string]any{}

	settings, err := models.GetPageSectionSettings(menuID)
	if err != nil {
		log.Printf("parseSectionRelations error: %v", err)
	}
	for _, s := range settings {
		if s.Type != "relation" {
			continue
		}
		entry := map[string]any{"table": models.RelationTypeMenu}

		if s.SelectionType == "multiple" {
			if id, err := models.GetMenuIDBySlug(s.Relation); err == nil {
				entry["menu_id"] = id
			}
		} else {
			ids := []int64{}
			for _, raw := range c.PostFormArray("relations[" + s.Key + "][id][]") {
				if id, err := strconv.ParseInt(raw, 10, 64); err == nil && id > 0 {
					ids = append(ids, id)
				}
			}
			entry["id"] = ids
		}
		out[s.Key] = entry
	}
	return out
}
