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

type sectionContext struct {
	Menu     models.Menu
	Slug     string
	Base     string
	ParentID int64
	GroupID  int64
	Parent   models.PageSection
	Group    models.PageSectionGroup
}

func sectionURL(base, action string, parentID, groupID int64) string {
	if parentID == 0 {
		return base + "/" + action
	}
	return fmt.Sprintf("%s/%s/%d/%d", base, action, parentID, groupID)
}

func sectionListURL(base string, parentID, groupID int64) string {
	return sectionURL(base, "items", parentID, groupID)
}

func (ctx sectionContext) ListURL() string {
	return sectionListURL(ctx.Base, ctx.ParentID, ctx.GroupID)
}

func (ctx sectionContext) LevelGroupID() int64 {
	if ctx.ParentID == 0 {
		return 0
	}
	return ctx.Parent.GroupID
}

func sectionNotFound(c *gin.Context) {
	c.String(http.StatusNotFound, "Section not found")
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
	ctx := sectionContext{
		Menu: menu,
		Slug: slug,
		Base: fmt.Sprintf("/admin/pages/%s/section/%d", slug, id),
	}

	if raw := c.Param("parent_id"); raw != "" {
		parentID, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || parentID <= 0 {
			sectionNotFound(c)
			return sectionContext{}, false
		}
		parent, err := models.GetPageSectionByID(parentID)
		if err != nil || parent.MenuID != menu.ID {
			sectionNotFound(c)
			return sectionContext{}, false
		}
		ctx.ParentID, ctx.Parent = parentID, parent
	}

	if raw := c.Param("group_id"); raw != "" {
		groupID, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || groupID <= 0 {
			sectionNotFound(c)
			return sectionContext{}, false
		}
		group, err := models.GetPageSectionGroup(groupID)
		if err != nil || group.MenuID != menu.ID || (ctx.ParentID > 0 && group.ParentGroupID != ctx.Parent.GroupID) {
			sectionNotFound(c)
			return sectionContext{}, false
		}
		ctx.GroupID, ctx.Group = groupID, group
	}
	return ctx, true
}

func sectionTitle(s models.PageSection) string {
	title := strings.TrimSpace(fmt.Sprint(helpers.SectionValue(s.Data, "title")))
	if title == "" || title == "<nil>" {
		return fmt.Sprintf("#%d", s.ID)
	}
	return title
}

type sectionCrumb struct {
	Title string
	URL   string
}

func buildSectionCrumbs(ctx sectionContext) []sectionCrumb {
	if ctx.ParentID == 0 {
		return nil
	}
	crumbs := []sectionCrumb{{Title: fmt.Sprint(helpers.SectionValue(ctx.Menu.Data, "title")), URL: ctx.Base + "/items"}}
	ancestors, err := models.PageSectionAncestors(ctx.ParentID)
	if err != nil {
		log.Printf("buildSectionCrumbs error: %v", err)
	}
	for _, a := range append(ancestors, ctx.Parent) {
		crumbs = append(crumbs, sectionCrumb{Title: sectionTitle(a), URL: sectionListURL(ctx.Base, a.ParentID, a.GroupID)})
	}
	return crumbs
}

func parseSectionID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("section_id"), 10, 64)
	if err != nil || id <= 0 {
		c.String(http.StatusBadRequest, "Invalid section ID")
		return 0, false
	}
	return id, true
}

func IndexSections(c *gin.Context) {
	ctx, ok := loadSectionContext(c)
	if !ok {
		return
	}

	var sections []models.PageSection
	var err error
	if ctx.ParentID == 0 {
		sections, err = models.GetPageSections(ctx.Menu.ID)
	} else {
		if ctx.GroupID == 0 {
			sectionNotFound(c)
			return
		}
		sections, err = models.GetChildPageSections(ctx.ParentID, ctx.GroupID)
	}
	if err != nil {
		log.Printf("IndexSections error: %v", err)
	}

	subgroups, err := models.GetPageSectionGroups(ctx.Menu.ID, ctx.GroupID)
	if err != nil {
		log.Printf("IndexSections groups error: %v", err)
	}

	settingsURL := ctx.Base + "/settings"
	if ctx.ParentID > 0 {
		settingsURL = fmt.Sprintf("%s/settings/%d/%d", ctx.Base, ctx.ParentID, ctx.GroupID)
	}

	controller.RenderPage(c, sectionIndexPage, gin.H{
		"title":       "Sections",
		"Heading":     "Sections",
		"globaltype":  "section",
		"menu":        ctx.Menu,
		"Base":        ctx.Base,
		"sections":    sections,
		"subgroups":   subgroups,
		"groupName":   ctx.Group.Name,
		"crumbs":      buildSectionCrumbs(ctx),
		"createURL":   sectionURL(ctx.Base, "create", ctx.ParentID, ctx.GroupID),
		"settingsURL": settingsURL,
	})
}

func ShowCreateSectionForm(c *gin.Context) {
	ctx, ok := loadSectionContext(c)
	if !ok {
		return
	}

	if ctx.ParentID > 0 && ctx.GroupID == 0 {
		sectionNotFound(c)
		return
	}

	section := models.PageSection{MenuID: ctx.Menu.ID, ParentID: ctx.ParentID, GroupID: ctx.GroupID, Status: true, PublishAt: time.Now()}
	renderSectionForm(c, http.StatusOK, sectionCreatePage, ctx, section, nil, nil, "")
}

func CreateSection(c *gin.Context) {
	ctx, ok := loadSectionContext(c)
	if !ok {
		return
	}

	if ctx.ParentID > 0 && ctx.GroupID == 0 {
		sectionNotFound(c)
		return
	}

	section := bindSection(c, ctx.Menu.ID, 0)
	section.ParentID, section.GroupID = ctx.ParentID, ctx.GroupID
	tr, common := parseSectionFields(c, ctx.Menu.ID, ctx.GroupID)

	data := menuData(tr, common)
	data["relations"] = parseSectionRelations(c, ctx.Menu.ID, ctx.GroupID)

	id, err := models.CreatePageSection(&section, data)
	if err != nil {
		log.Printf("CreateSection error: %v", err)
		renderSectionForm(c, http.StatusInternalServerError, sectionCreatePage, ctx, section, tr, common, "Failed to create section")
		return
	}

	SectionImageStore.SaveFormImages(c, id)
	c.Redirect(http.StatusFound, ctx.ListURL())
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

	existing, err := models.GetPageSectionByID(id)
	if err != nil {
		handleSectionLoadError(c, "UpdateSection", err)
		return
	}

	section := bindSection(c, ctx.Menu.ID, id)
	section.ParentID, section.GroupID = existing.ParentID, existing.GroupID
	tr, common := parseSectionFields(c, ctx.Menu.ID, existing.GroupID)

	data := menuData(tr, common)
	data["relations"] = parseSectionRelations(c, ctx.Menu.ID, existing.GroupID)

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
	c.Redirect(http.StatusFound, sectionListURL(ctx.Base, existing.ParentID, existing.GroupID))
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

	existing, err := models.GetPageSectionByID(id)
	if err != nil {
		handleSectionLoadError(c, "DeleteSection", err)
		return
	}

	files, err := models.DeletePageSection(id)
	if err != nil {
		handleSectionLoadError(c, "DeleteSection", err)
		return
	}
	removeStoredFiles(files)
	c.Redirect(http.StatusFound, sectionListURL(ctx.Base, existing.ParentID, existing.GroupID))
}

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

func SectionGroupSettings(c *gin.Context) {
	ctx, ok := loadSectionContext(c)
	if !ok {
		return
	}
	if ctx.ParentID == 0 {
		sectionNotFound(c)
		return
	}

	rows := models.DefaultSectionSettingInputs()
	if ctx.GroupID > 0 {
		var err error
		rows, err = models.GetPageSectionGroupSettings(ctx.Menu.ID, ctx.GroupID)
		if err != nil {
			log.Printf("SectionGroupSettings error: %v", err)
			renderSectionSettings(c, http.StatusInternalServerError, ctx, nil, ctx.Group.Name, "Failed to load settings")
			return
		}
	}
	renderSectionSettings(c, http.StatusOK, ctx, rows, ctx.Group.Name, "")
}

func UpdateSectionGroupSettings(c *gin.Context) {
	ctx, ok := loadSectionContext(c)
	if !ok {
		return
	}
	if ctx.ParentID == 0 {
		sectionNotFound(c)
		return
	}
	if err := c.Request.ParseForm(); err != nil {
		c.String(http.StatusBadRequest, "Invalid form")
		return
	}

	name := strings.TrimSpace(c.PostForm("category"))
	items := parseSettingsForm(c)

	if name == "" {
		renderSectionSettings(c, http.StatusBadRequest, ctx, items, name, "Category name is required")
		return
	}
	seen := map[string]bool{}
	for _, it := range items {
		if seen[it.Key] {
			renderSectionSettings(c, http.StatusBadRequest, ctx, items, name, "Duplicate key name found: "+it.Key)
			return
		}
		seen[it.Key] = true
	}

	groupID, created := ctx.GroupID, false
	var err error
	if groupID == 0 {
		groupID, err = models.CreatePageSectionGroup(ctx.Menu.ID, ctx.Parent.GroupID, name)
		created = err == nil
	} else if name != ctx.Group.Name {
		err = models.RenamePageSectionGroup(groupID, name)
	}
	if errors.Is(err, models.ErrGroupNameTaken) {
		renderSectionSettings(c, http.StatusBadRequest, ctx, items, name, "A category with this name already exists")
		return
	}
	if err == nil {
		err = models.SavePageSectionGroupSettings(ctx.Menu.ID, groupID, items)
	}
	if err != nil {
		log.Printf("UpdateSectionGroupSettings error: %v", err)
		if created {
			_, _ = models.DeletePageSectionGroup(groupID)
		}
		renderSectionSettings(c, http.StatusInternalServerError, ctx, items, name, "Failed to save settings")
		return
	}
	c.Redirect(http.StatusFound, fmt.Sprintf("%s/settings/%d/%d", ctx.Base, ctx.ParentID, groupID))
}

func DeleteSectionGroup(c *gin.Context) {
	ctx, ok := loadSectionContext(c)
	if !ok {
		return
	}
	if ctx.GroupID == 0 || ctx.ParentID == 0 {
		sectionNotFound(c)
		return
	}

	files, err := models.DeletePageSectionGroup(ctx.GroupID)
	if err != nil {
		handleSectionLoadError(c, "DeleteSectionGroup", err)
		return
	}
	removeStoredFiles(files)
	c.Redirect(http.StatusFound, sectionListURL(ctx.Base, ctx.Parent.ParentID, ctx.Parent.GroupID))
}

func renderSectionSettings(c *gin.Context, status int, ctx sectionContext, rows []models.MenuSettingInput, name, errMsg string) {
	data := gin.H{
		"title":      "Section Settings",
		"Heading":    "Section Settings",
		"globaltype": "section",
		"settings":   buildSectionSettingsPage(ctx, rows),
	}
	page := data["settings"].(menuSettingsPage)
	page.Category = name
	data["settings"] = page
	if errMsg != "" {
		data["Error"] = errMsg
	}
	controller.RenderPageWithStatus(c, status, sectionSettingsPage, data)
}

func buildSectionSettingsPage(ctx sectionContext, rows []models.MenuSettingInput) menuSettingsPage {
	page := buildMenuSettingsPage(rows)
	page.Title = "Section Settings"
	page.Description = "Fields shown in the section create and edit forms."
	page.BackURL = ctx.Base + "/items"
	page.ActionURL = ctx.Base + "/settings"

	if ctx.ParentID > 0 {
		page.ParentID = ctx.ParentID
		page.Category = ctx.Group.Name
		page.BackURL = sectionListURL(ctx.Base, ctx.Parent.ParentID, ctx.Parent.GroupID)
		page.ActionURL = fmt.Sprintf("%s/settings/%d", ctx.Base, ctx.ParentID)
		if ctx.GroupID > 0 {
			page.BackURL = ctx.ListURL()
			page.ActionURL = fmt.Sprintf("%s/settings/%d/%d", ctx.Base, ctx.ParentID, ctx.GroupID)
			page.SubsectionURL = sectionURL(ctx.Base, "create", ctx.ParentID, ctx.GroupID)
			page.DeleteURL = fmt.Sprintf("%s/settings/%d/%d/delete", ctx.Base, ctx.ParentID, ctx.GroupID)
		}
	}

	menus := relationMenuOptions(ctx.Menu.ID)
	for i := range page.Fields {
		page.Fields[i].Menus = menus
	}
	page.TemplateField.Menus = menus
	return page
}

type sectionFormView struct {
	Action    string
	BackURL   string
	IsEdit    bool
	Langs     []menuLangView
	Relations []sectionRelationView
	Common    []menuFieldView
	Slug      string
	PublishAt string
	Status    bool
	AutoSlug  bool
}

func renderSectionForm(c *gin.Context, status int, page string, ctx sectionContext,
	section models.PageSection, tr map[string]map[string]string, common map[string]string, errMsg string) {
	isEdit := section.ID > 0

	action := sectionURL(ctx.Base, "store", section.ParentID, section.GroupID)
	if isEdit {
		action = fmt.Sprintf("%s/item/%d/update", ctx.Base, section.ID)
	}

	langs, err := models.GetAllLangs()
	if err != nil {
		log.Printf("renderSectionForm langs error: %v", err)
	}
	settings, err := models.GetPageSectionGroupSettings(ctx.Menu.ID, section.GroupID)
	if err != nil {
		log.Printf("renderSectionForm settings error: %v", err)
	}

	form := sectionFormView{
		Action:    action,
		BackURL:   sectionListURL(ctx.Base, section.ParentID, section.GroupID),
		IsEdit:    isEdit,
		Slug:      section.Slug,
		PublishAt: section.PublishAt.Format("2006-01-02"),
		Status:    section.Status,
		AutoSlug:  section.Slug == "",
	}

	form.Langs, form.Common = buildFieldViews(langs, settings, tr, common)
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

func sectionFieldValues(data map[string]any) (map[string]map[string]string, map[string]string) {
	tr := map[string]map[string]string{}
	common := map[string]string{}

	for key, val := range data {
		if key == "relations" {
			continue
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

func parseSectionFields(c *gin.Context, menuID, groupID int64) (map[string]map[string]string, map[string]string) {
	settings, err := models.GetPageSectionGroupSettings(menuID, groupID)
	if err != nil {
		log.Printf("parseSectionFields settings error: %v", err)
	}
	return parseFields(c, settings)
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

type sectionRelationChoice struct {
	ID       int64
	Title    string
	Selected bool
}

type sectionRelationView struct {
	Label    string
	Key      string
	Multiple bool
	Choices  []sectionRelationChoice
}

func buildRelationViews(settings []models.MenuSettingInput, data map[string]any) []sectionRelationView {
	saved, _ := data["relations"].(map[string]any)

	views := []sectionRelationView{}
	for _, s := range settings {
		if s.Type != "relation" {
			continue
		}
		v := sectionRelationView{Label: s.Label, Key: s.Key, Multiple: s.SelectionType == "multiple"}

		if !v.Multiple {
			picked := map[int64]bool{}
			entry, _ := saved[s.Key].(map[string]any)
			ids, _ := entry["id"].([]any)
			for _, raw := range ids {
				if f, ok := raw.(float64); ok {
					picked[int64(f)] = true
				}
			}
			for _, choice := range relationChoices(s.Relation) {
				choice.Selected = picked[choice.ID]
				v.Choices = append(v.Choices, choice)
			}
		}
		views = append(views, v)
	}
	return views
}

func relationChoices(relation string) []sectionRelationChoice {
	choices := []sectionRelationChoice{}
	add := func(id int64, data map[string]any) {
		title := fmt.Sprint(helpers.SectionValue(data, "title"))
		if title == "" || title == "<nil>" {
			title = fmt.Sprintf("#%d", id)
		}
		choices = append(choices, sectionRelationChoice{ID: id, Title: title})
	}

	if category, ok := strings.CutPrefix(relation, models.ContentRelationPrefix); ok {
		items, err := models.GetContents(category, "")
		if err != nil {
			log.Printf("relation content %q error: %v", category, err)
		}
		for _, item := range items {
			add(item.ID, item.Data)
		}
		return choices
	}

	menuID, err := models.GetMenuIDBySlug(relation)
	if err != nil {
		log.Printf("relation menu %q not found: %v", relation, err)
		return choices
	}
	sections, err := models.GetPageSections(menuID)
	if err != nil {
		log.Printf("relation menu %q sections error: %v", relation, err)
	}
	for _, sec := range sections {
		add(sec.ID, sec.Data)
	}
	return choices
}

func parseSectionRelations(c *gin.Context, menuID, groupID int64) map[string]any {
	out := map[string]any{}

	settings, err := models.GetPageSectionGroupSettings(menuID, groupID)
	if err != nil {
		log.Printf("parseSectionRelations error: %v", err)
	}
	for _, s := range settings {
		if s.Type != "relation" {
			continue
		}
		category, isContent := strings.CutPrefix(s.Relation, models.ContentRelationPrefix)
		entry := map[string]any{"table": models.RelationTypeMenu}
		if isContent {
			entry["table"] = models.RelationTypeContent
		}

		switch {
		case s.SelectionType != "multiple":
			ids := []int64{}
			for _, raw := range c.PostFormArray("relations[" + s.Key + "][id][]") {
				if id, err := strconv.ParseInt(raw, 10, 64); err == nil && id > 0 {
					ids = append(ids, id)
				}
			}
			entry["id"] = ids
		case isContent:
			entry["category"] = category
		default:
			if id, err := models.GetMenuIDBySlug(s.Relation); err == nil {
				entry["menu_id"] = id
			}
		}
		out[s.Key] = entry
	}
	return out
}
