package admin

import (
	"DynamicAdmin/app/controller"
	"DynamicAdmin/app/helpers"
	"DynamicAdmin/app/models"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type menuSettingFieldData struct {
	ID             string
	Key            string
	Label          string
	Type           string
	Sort           int64
	Options        string
	Relation       string
	SelectionType  string
	Required       string
	IsTranslatable string
}

type menuSettingFieldView struct {
	Index   any
	Field   menuSettingFieldData
	Context string
	Menus   []relationMenuOption // page-section settings: menus a "relation" field can point at
}

type menuSettingsPage struct {
	Title         string
	Description   string
	BackURL       string
	ActionURL     string
	Context       string
	SubsectionURL string
	RelationURL   string
	CurrentID     int64
	ParentID      int64
	Category      string
	Fields        []menuSettingFieldView
	TemplateField menuSettingFieldView
}

func onOff(b bool) string {
	if b {
		return "on"
	}
	return ""
}

func buildMenuSettingsPage(rows []models.MenuSettingInput) menuSettingsPage {
	page := menuSettingsPage{
		Title:       "Menu Settings",
		Description: "Fields shown in the menu create and edit forms.",
		BackURL:     menusBasePath,
		ActionURL:   menusBasePath + "/settings",
		Context:     "menu",
	}
	for i, r := range rows {
		page.Fields = append(page.Fields, menuSettingFieldView{
			Index: i, Context: page.Context,
			Field: menuSettingFieldData{
				ID: strconv.FormatInt(r.ID, 10), Key: r.Key, Label: r.Label, Type: r.Type,
				Sort: r.SortOrder, Options: strings.Join(r.Options, ","), Relation: r.Relation, SelectionType: r.SelectionType,
				Required: onOff(r.Required), IsTranslatable: onOff(r.IsTranslatable),
			},
		})
	}
	// blank row for the "Add field" button; the JS swaps __INDEX__-style indexes itself
	page.TemplateField = menuSettingFieldView{
		Index: "__INDEX__", Context: page.Context,
		Field: menuSettingFieldData{Type: "text", Required: "on", IsTranslatable: "on"},
	}
	return page
}

func MenuSettings(c *gin.Context) {
	rows, err := models.GetMenuSettingRows()
	if err != nil {
		log.Printf("MenuSettings error: %v", err)
		controller.RenderPageWithStatus(c, http.StatusInternalServerError, "admin/pages/menu/settings", gin.H{
			"title":      "Menu Settings",
			"Heading":    "Menu Settings",
			"globaltype": "menu",
			"settings":   buildMenuSettingsPage(nil),
			"Error":      "Failed to load settings",
		})
		return
	}

	controller.RenderPageWithStatus(c, http.StatusOK, "admin/pages/menu/settings", gin.H{
		"title":      "Menu Settings",
		"Heading":    "Menu Settings",
		"globaltype": "menu",
		"settings":   buildMenuSettingsPage(rows),
	})
}

func UpdateMenuSettings(c *gin.Context) {
	if err := c.Request.ParseForm(); err != nil {
		controller.RenderPageWithStatus(c, http.StatusBadRequest, "admin/pages/menu/settings", gin.H{
			"title":      "Menu Settings",
			"Heading":    "Menu Settings",
			"globaltype": "menu",
			"settings":   buildMenuSettingsPage(nil),
			"Error":      "Invalid form",
		})
		return
	}

	items := parseSettingsForm(c)

	if err := models.SaveMenuSettings(items); err != nil {
		log.Printf("UpdateMenuSettings error: %v", err)
		rows, _ := models.GetMenuSettingRows()
		controller.RenderPageWithStatus(c, http.StatusInternalServerError, "admin/pages/menu/settings", gin.H{
			"title":      "Menu Settings",
			"Heading":    "Menu Settings",
			"globaltype": "menu",
			"settings":   buildMenuSettingsPage(rows),
			"Error":      "Failed to save settings",
		})
		return
	}
	c.Redirect(http.StatusFound, menusBasePath+"/settings")
}

// parseSettingsForm reads fields[N][key|label|type|sort|options|relation|required|is_translatable|id] (shared by menu and page-section settings).
func parseSettingsForm(c *gin.Context) []models.MenuSettingInput {
	indexes := map[int]bool{}
	for name := range c.Request.PostForm {
		if strings.HasPrefix(name, "fields[") {
			end := strings.Index(name, "]")
			if end > len("fields[") {
				if n, err := strconv.Atoi(name[len("fields["):end]); err == nil {
					indexes[n] = true
				}
			}
		}
	}
	order := make([]int, 0, len(indexes))
	for n := range indexes {
		order = append(order, n)
	}
	sort.Ints(order)

	items := []models.MenuSettingInput{}
	for _, n := range order {
		get := func(k string) string {
			return strings.TrimSpace(c.PostForm("fields[" + strconv.Itoa(n) + "][" + k + "]"))
		}
		key := get("key")
		if key == "" {
			continue
		}
		id, _ := strconv.ParseInt(get("id"), 10, 64)
		sortOrder, _ := strconv.ParseInt(get("sort"), 10, 64)
		var opts []string
		for _, o := range strings.Split(get("options"), ",") {
			if o = strings.TrimSpace(o); o != "" {
				opts = append(opts, o)
			}
		}
		typ := get("type")
		if typ == "" {
			typ = "text"
		}
		label := get("label")
		if label == "" {
			label = key
		}
		items = append(items, models.MenuSettingInput{
			ID: id, Key: key, Label: label, Type: typ, SortOrder: sortOrder, Options: opts,
			Relation: get("relation"), SelectionType: get("selection_type"),
			Required: get("required") == "on", IsTranslatable: get("is_translatable") == "on",
		})
	}
	return items
}

// relationMenuOption is one menu in the "relation" dropdown (value = menu slug).
type relationMenuOption struct {
	Slug  string
	Title string
}

// relationMenuOptions lists the menus a relation field can point at: menus that have a slug, except the current one.
func relationMenuOptions(excludeID int64) []relationMenuOption {
	menus, err := models.GetAllMenus()
	if err != nil {
		log.Printf("relationMenuOptions error: %v", err)
		return nil
	}
	out := []relationMenuOption{}
	for _, m := range menus {
		if m.Slug == "" || m.ID == excludeID {
			continue
		}
		out = append(out, relationMenuOption{Slug: m.Slug, Title: menuTitle(m)})
	}

	// content categories can be targets too (value "content:<category>")
	categories, err := models.GetContentCategories()
	if err != nil {
		log.Printf("relationMenuOptions categories error: %v", err)
	}
	for _, category := range categories {
		out = append(out, relationMenuOption{Slug: models.ContentRelationPrefix + category, Title: "Content: " + category})
	}
	return out
}

// menuTitle is the menu's title in the default language, or "#id" when it has none.
func menuTitle(m models.Menu) string {
	if t := fmt.Sprint(helpers.SectionValue(m.Data, "title")); t != "" && t != "<nil>" {
		return t
	}
	return fmt.Sprintf("#%d", m.ID)
}
