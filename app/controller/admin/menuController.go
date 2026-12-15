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

	"github.com/gin-gonic/gin"
)

const (
	menusBasePath  = "/admin/menus"
	menuCreatePage = "admin/pages/menu/create"
	menuEditPage   = "admin/pages/menu/edit"
	menuIndexPage  = "admin/pages/menu/index"
)

type menuSortRequest struct {
	Order []models.MenuSortItem `json:"order" binding:"required"`
}

func IndexMenus(c *gin.Context) {
	menus, err := models.GetAllMenus()
	if err != nil {
		log.Printf("IndexMenus error: %v", err)
		renderMenuIndexError(c, http.StatusInternalServerError, "Меню", "Failed to load menus")
		return
	}

	menuTree := models.BuildMenuTree(menus)
	fmt.Println(menuTree)
	controller.RenderPage(c, menuIndexPage, gin.H{
		"title":      "Меню",
		"Heading":    "Меню",
		"globaltype": "menu",
		"menus":      menuTree,
	})
}

func ShowMenu(c *gin.Context) {
	id, ok := parseMenuID(c, "id")
	if !ok {
		return
	}

	menu, err := models.GetMenuByID(id)
	if err != nil {
		handleMenuLoadError(c, "ShowMenu", err)
		return
	}

	controller.RenderPage(c, "admin/pages/menu/show", gin.H{
		"title":      "Menu Details",
		"Heading":    "Menu Details",
		"globaltype": "menu",
		"menu":       menu,
	})
}

// ---------- Создание ----------

func ShowCreateMenuForm(c *gin.Context) {
	controller.RenderPageWithStatus(c, http.StatusOK, menuCreatePage, withMenuMedia(gin.H{
		"title":      "Create Menu",
		"Heading":    "Create Menu",
		"globaltype": "menu",
		"form":       buildMenuForm(false, models.Menu{Status: true}, nil, nil),
	}, 0))
}

func CreateMenu(c *gin.Context) {
	menu := bindMenuForm(c, 0)
	tr, common := parseMenuFields(c)

	menuID, err := models.CreateMenu(&menu, menuData(tr, common))
	if err != nil {
		log.Printf("CreateMenu error: %v", err)
		// повторный показ формы с введёнными данными (аналог old())
		controller.RenderPageWithStatus(c, http.StatusInternalServerError, menuCreatePage, withMenuMedia(gin.H{
			"title":      "Create Menu",
			"Heading":    "Create Menu",
			"globaltype": "menu",
			"form":       buildMenuForm(false, menu, tr, common),
			"Error":      "Failed to create menu item",
		}, 0))
		return
	}

	MenuImageStore.SaveFormImages(c, menuID)
	c.Redirect(http.StatusFound, menusBasePath)
}

// ---------- Редактирование ----------

func ShowEditMenuForm(c *gin.Context) {
	id, ok := parseMenuID(c, "id")
	if !ok {
		return
	}

	menu, err := models.GetMenuByID(id)
	if err != nil {
		handleMenuLoadError(c, "ShowEditMenuForm", err)
		return
	}

	tr, common := loadMenuFieldValues(id)
	controller.RenderPageWithStatus(c, http.StatusOK, menuEditPage, withMenuMedia(gin.H{
		"title":      "Edit Menu",
		"Heading":    "Edit Menu",
		"globaltype": "menu",
		"form":       buildMenuForm(true, menu, tr, common),
	}, id))
}

func UpdateMenu(c *gin.Context) {
	id, ok := parseMenuID(c, "id")
	if !ok {
		return
	}

	menu := bindMenuForm(c, id)
	tr, common := parseMenuFields(c)

	if err := models.UpdateMenu(&menu, menuData(tr, common)); err != nil {
		status := http.StatusInternalServerError
		msg := "Failed to update menu item"
		if errors.Is(err, sql.ErrNoRows) {
			status = http.StatusNotFound
			msg = "Menu item not found"
		} else {
			log.Printf("UpdateMenu error: %v", err)
		}
		controller.RenderPageWithStatus(c, status, menuEditPage, withMenuMedia(gin.H{
			"title":      "Edit Menu",
			"Heading":    "Edit Menu",
			"globaltype": "menu",
			"form":       buildMenuForm(true, menu, tr, common),
			"Error":      msg,
		}, id))
		return
	}

	c.Redirect(http.StatusFound, menusBasePath)
}

// buildMenuForm только собирает данные для create.html / edit.html (ничего не рендерит).
func buildMenuForm(isEdit bool, menu models.Menu,
	tr map[string]map[string]string, common map[string]string) menuFormView {

	action := menusBasePath
	if isEdit {
		action = menusBasePath + "/" + strconv.FormatInt(menu.ID, 10) + "/update"
	}

	langs, err := models.GetAllLangs()
	if err != nil {
		log.Printf("buildMenuForm langs error: %v", err)
	}
	settings, err := models.GetMenuSettings(!isEdit) // как было: create → true, edit → false
	if err != nil {
		log.Printf("buildMenuForm settings error: %v", err)
	}
	parents, err := models.GetMenuOptions(menu.ID) // при создании ID = 0
	if err != nil {
		log.Printf("buildMenuForm parents error: %v", err)
	}

	return newMenuFormView(action, isEdit, menu, langs, settings, parents, tr, common)
}

// loadMenuFieldValues — сохранённые значения полей для edit.html.

// ---------- AJAX: статус / сортировка ----------

func UpdateMenuSort(c *gin.Context) {
	id, ok := parseMenuID(c, "id")
	if !ok {
		return
	}

	sortOrder, err := strconv.ParseInt(strings.TrimSpace(c.PostForm("sort_order")), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid sort_order"})
		return
	}

	if err := models.UpdateMenuSortOrder(id, sortOrder); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"message": "Menu item not found"})
			return
		}
		log.Printf("UpdateMenuSort error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to update sort order"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"id": id, "sort_order": sortOrder})
}

func UpdateMenuStatus(c *gin.Context) {
	id, ok := parseMenuID(c, "id")
	if !ok {
		return
	}

	status := parseMenuBool(c.PostForm("status"), false)
	if err := models.UpdateMenuStatus(id, status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"message": "Menu item not found"})
			return
		}
		log.Printf("UpdateMenuStatus error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to update status"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"id": id, "status": status})
}

func UpdateMenusSortOrder(c *gin.Context) {
	var req menuSortRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid sort payload", "error": err.Error()})
		return
	}

	if err := models.ReorderMenus(req.Order); err != nil {
		log.Printf("UpdateMenusSortOrder error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to reorder menus"})
		return
	}

	c.JSON(http.StatusOK, req)
}

func DeleteMenu(c *gin.Context) {
	id, ok := parseMenuID(c, "id")
	if !ok {
		return
	}

	files, err := models.DeleteMenu(id)
	if err != nil {
		if errors.Is(err, models.ErrMenuHasContent) {
			menus, _ := models.GetAllMenus()
			controller.RenderPageWithStatus(c, http.StatusConflict, menuIndexPage, gin.H{
				"title":      "Меню",
				"Heading":    "Меню",
				"globaltype": "menu",
				"menus":      models.BuildMenuTree(menus),
				"Error":      "This menu has page content. Delete its sections first, then delete the menu.",
			})
			return
		}
		if errors.Is(err, sql.ErrNoRows) {
			renderMenuIndexError(c, http.StatusNotFound, "Not Found", "Menu item not found")
			return
		}
		log.Printf("DeleteMenu error: %v", err)
		renderMenuIndexError(c, http.StatusInternalServerError, "Error", "Failed to delete menu item")
		return
	}

	removeStoredFiles(files)
	c.Redirect(http.StatusFound, menusBasePath)
}

// ---------- Helpers ----------

func bindMenuForm(c *gin.Context, id int64) models.Menu {
	sortOrder, _ := strconv.ParseInt(strings.TrimSpace(c.PostForm("sort_order")), 10, 64)
	if sortOrder < 0 {
		sortOrder = 0
	}

	var parentID *int64
	if rawParent := strings.TrimSpace(c.PostForm("parent_id")); rawParent != "" && rawParent != "0" {
		if pid, err := strconv.ParseInt(rawParent, 10, 64); err == nil && pid > 0 {
			parentID = &pid
		}
	}

	return models.Menu{
		ID:        id,
		ParentID:  parentID,
		Type:      strings.TrimSpace(c.PostForm("type")),
		Slug:      menuSlugFor(c),
		URL:       strings.TrimSpace(c.PostForm("url")),
		Icon:      strings.TrimSpace(c.PostForm("icon")),
		SortOrder: sortOrder,
		// снятый чекбокс не отправляется → false (раньше по умолчанию было true и статус нельзя было выключить)
		Status: parseMenuBool(c.PostForm("status"), false),
	}
}

func parseMenuBool(raw string, defaultVal bool) bool {
	val := strings.ToLower(strings.TrimSpace(raw))
	if val == "" {
		return defaultVal
	}
	switch val {
	case "1", "true", "on", "yes":
		return true
	case "0", "false", "off", "no":
		return false
	default:
		return defaultVal
	}
}

func parseMenuID(c *gin.Context, param string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(param), 10, 64)
	if err != nil || id <= 0 {
		renderMenuIndexError(c, http.StatusBadRequest, "Invalid Request", "Invalid ID")
		return 0, false
	}
	return id, true
}

func handleMenuLoadError(c *gin.Context, where string, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		renderMenuIndexError(c, http.StatusNotFound, "Not Found", "Menu item not found")
		return
	}
	log.Printf("%s error: %v", where, err)
	renderMenuIndexError(c, http.StatusInternalServerError, "Error", "Failed to load menu item")
}

func renderMenuIndexError(c *gin.Context, status int, title, msg string) {
	controller.RenderPageWithStatus(c, status, menuIndexPage, gin.H{
		"title":      title,
		"Heading":    "Меню",
		"globaltype": "menu",
		"Error":      msg,
	})
}

// menuSlugFor returns the slug typed/auto-filled in the form (JS), only for "page" and "section" items.
func menuSlugFor(c *gin.Context) string {
	if t := strings.TrimSpace(c.PostForm("type")); t != "page" && t != "section" {
		return ""
	}
	return strings.TrimSpace(c.PostForm("slug"))
}

// Значения полей для edit.html из menus.data (translation.<locale>.<key> и общие поля в корне).
func loadMenuFieldValues(id int64) (map[string]map[string]string, map[string]string) {
	tr, common, err := models.GetMenuFieldValues(id)
	if err != nil {
		log.Printf("loadMenuFieldValues error: %v", err)
	}
	return tr, common
}

// ---------- Form view (данные для create.html / edit.html) ----------

// menuFieldView — одно динамическое поле формы (menu-create-field / menu-edit-field).
type menuFieldView struct {
	Label   string
	Name    string
	Type    string
	Value   string
	Options []string
}

type menuLangView struct {
	Code   string
	Name   string
	Flag   string
	Fields []menuFieldView
}

type menuParentView struct {
	ID       int64
	Title    string
	Selected bool
}

type menuTypeView struct {
	Value    string
	Label    string
	Selected bool
}

type menuFormView struct {
	Action    string
	IsEdit    bool
	Langs     []menuLangView
	Common    []menuFieldView
	Parents   []menuParentView
	Types     []menuTypeView
	Slug      string
	URL       string
	Icon      string
	QuickLink bool
	ShowAdmin bool
	Status    bool
	AutoSlug  bool
}

var menuTypes = []string{"category", "page", "url", "section"}

func translatedFieldName(locale, key string) string {
	return fmt.Sprintf("translations[%s][%s]", locale, key)
}

func newMenuFormView(action string, isEdit bool, menu models.Menu,
	langs []models.Lang, settings []models.MenuSetting, parents []models.Menu,
	tr map[string]map[string]string, common map[string]string) menuFormView {

	view := menuFormView{
		Action:    action,
		IsEdit:    isEdit,
		URL:       menu.URL,
		Slug:      menu.Slug,
		Icon:      menu.Icon,
		ShowAdmin: true,
		Status:    menu.Status,
		AutoSlug:  menu.Slug == "", // fill from the title only while no slug exists
	}

	for _, l := range langs {
		lv := menuLangView{Code: l.Code, Name: l.Name, Flag: l.FlagIcon}
		for _, s := range settings {
			if !s.IsTranslatable {
				continue
			}
			lv.Fields = append(lv.Fields, menuFieldView{
				Label: s.Label, Name: translatedFieldName(l.Code, s.Key),
				Type: s.Type, Options: s.Options, Value: tr[l.Code][s.Key],
			})
		}
		view.Langs = append(view.Langs, lv)
	}

	for _, s := range settings {
		if s.IsTranslatable {
			continue
		}
		view.Common = append(view.Common, menuFieldView{
			Label: s.Label, Name: s.Key, Type: s.Type, Options: s.Options, Value: common[s.Key],
		})
	}

	for _, p := range parents {
		// title from data.translation (default language), the id only when there is none
		title := fmt.Sprint(helpers.SectionValue(p.Data, "title"))
		if title == "" || title == "<nil>" {
			title = fmt.Sprintf("#%d", p.ID)
		}
		if p.URL != "" {
			title += " (" + p.URL + ")"
		}
		view.Parents = append(view.Parents, menuParentView{
			ID: p.ID, Title: title, Selected: menu.ParentID != nil && *menu.ParentID == p.ID,
		})
	}

	currentType := menu.Type
	if currentType == "" {
		currentType = "category"
	}
	for _, t := range menuTypes {
		view.Types = append(view.Types, menuTypeView{Value: t, Label: t, Selected: t == currentType})
	}

	return view
}

// parseMenuFields читает переводимые (по языкам) и общие поля из формы.
func parseMenuFields(c *gin.Context) (map[string]map[string]string, map[string]string) {
	tr := map[string]map[string]string{}
	common := map[string]string{}

	langs, err := models.GetAllLangs()
	if err != nil {
		log.Printf("parseMenuFields langs error: %v", err)
	}
	settings, err := models.GetMenuSettings(false)
	if err != nil {
		log.Printf("parseMenuFields settings error: %v", err)
	}

	for _, s := range settings {
		if s.IsTranslatable {
			for _, l := range langs {
				if tr[l.Code] == nil {
					tr[l.Code] = map[string]string{}
				}
				tr[l.Code][s.Key] = c.PostForm(translatedFieldName(l.Code, s.Key))
			}
		} else {
			common[s.Key] = c.PostForm(s.Key)
		}
	}
	return tr, common
}

// menuData собирает JSON для menus.data: общие поля в корне, переводы под ключом "translation".
// Ключ "translation" добавляется только если есть переводимые поля.
func menuData(tr map[string]map[string]string, common map[string]string) map[string]any {
	data := make(map[string]any, len(common)+1)
	for k, v := range common {
		data[k] = v
	}
	if len(tr) > 0 {
		data["translation"] = tr
	}
	return data
}

// withMenuMedia adds the media modal values (MediaConfig, MediaImages, ...) to the page data.
// menuID == 0 is the create form: files are sent together with the form.
func withMenuMedia(data gin.H, menuID int64) gin.H {
	files := []mediaFile{}
	if menuID > 0 {
		images, err := models.GetMenuImages(menuID)
		if err != nil {
			log.Printf("withMenuMedia error: %v", err)
		}
		for _, img := range images {
			files = append(files, mediaFile{ID: img.ID, Path: img.Image, Main: img.Main})
		}
	}
	base := fmt.Sprintf("%s/%d", menusBasePath, menuID)
	for k, v := range MenuImageStore.MediaData(base, menuID, files) {
		data[k] = v
	}
	return data
}
