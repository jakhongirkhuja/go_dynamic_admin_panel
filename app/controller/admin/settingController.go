package admin

import (
	"DynamicAdmin/app/controller"
	"DynamicAdmin/app/helpers"
	"DynamicAdmin/app/models"
	"fmt"
	"log"
	"net/http"
	"net/mail"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	settingsBasePath = "/admin/settings"
	settingsPage     = "admin/pages/settings/index"
)

// settingLangView is one language tab of the settings form.
type settingLangView struct {
	Code, Name, Flag                     string
	Default                              bool
	Title, MetaDescription, MetaKeywords string
	WeekShort, WeekLong                  string
	MonthShort, MonthLong                string
}

type settingOption struct {
	ID       int64
	Title    string
	Selected bool
}

func ShowSettings(c *gin.Context) {
	s, err := models.GetSetting()
	if err != nil {
		log.Printf("ShowSettings error: %v", err)
		c.String(http.StatusInternalServerError, "Failed to load settings")
		return
	}
	renderSettings(c, http.StatusOK, s, "")
}

func SaveSettings(c *gin.Context) {
	s, err := models.GetSetting()
	if err != nil {
		log.Printf("SaveSettings error: %v", err)
		c.String(http.StatusInternalServerError, "Failed to load settings")
		return
	}
	langs, _ := models.GetAllLangs()

	// translated fields: only the languages on the form change, the others keep their values
	fields := []struct {
		name  string
		texts *models.Texts
		max   int
	}{
		{"title", &s.Title, 255}, {"meta_description", &s.MetaDescription, 500}, {"meta_keywords", &s.MetaKeywords, 500},
		{"week_short", &s.WeekShort, 1000}, {"week_long", &s.WeekLong, 500},
		{"month_short", &s.MonthShort, 1000}, {"month_long", &s.MonthLong, 1000},
	}
	tooLong := ""
	for _, f := range fields {
		if *f.texts == nil {
			*f.texts = models.Texts{}
		}
		for _, l := range langs {
			if !l.Status {
				continue
			}
			v, posted := c.GetPostForm(f.name + "[" + l.Code + "]")
			if !posted {
				continue
			}
			v = strings.TrimSpace(v)
			if len([]rune(v)) > f.max {
				tooLong = fmt.Sprintf(helpers.T(c.GetString("admin_locale"), "%s (%s): max %d characters"), f.name, l.Code, f.max)
			}
			if v == "" {
				delete(*f.texts, l.Code)
			} else {
				(*f.texts)[l.Code] = v
			}
		}
	}

	s.Email = strings.TrimSpace(c.PostForm("email"))
	s.Status = parseMenuBool(c.PostForm("status"), false)
	s.DefaultLang = c.PostForm("default_lang")
	s.AdminIPs = strings.TrimSpace(c.PostForm("admin_ips"))
	s.BotToken = strings.TrimSpace(c.PostForm("bot_token"))
	s.ChatID = strings.TrimSpace(c.PostForm("chat_id"))
	s.SearchIDs = pageIDs(c.PostFormArray("search_ids[]"))
	s.SortingIDs = pageIDs(c.PostFormArray("sorting_ids[]"))

	msg := tooLong
	if msg == "" && s.Email != "" {
		if _, err := mail.ParseAddress(s.Email); err != nil {
			msg = "Неверный e-mail"
		}
	}
	if msg == "" && s.AdminIPs != "" {
		// a wrong list would lock everybody out, you included
		if ips, bad := helpers.SplitIPList(s.AdminIPs); bad != "" {
			msg = "Invalid IP address: " + bad
		} else if len(ips) == 0 || !helpers.AdminIPAllowed(s.AdminIPs, c.ClientIP()) {
			msg = "Your current IP address must be in the list, otherwise you lose access: " + c.ClientIP()
		}
	}
	if msg == "" && (len(s.BotToken) > 500 || len(s.ChatID) > 255) {
		msg = "Telegram: слишком длинное значение"
	}
	if msg == "" {
		if ok, err := models.LangCodeExists(s.DefaultLang); err != nil || !ok {
			msg = "Выберите язык по умолчанию"
		}
	}
	if msg != "" {
		renderSettings(c, http.StatusBadRequest, s, msg)
		return
	}

	if err := models.SaveSetting(s); err != nil {
		log.Printf("SaveSettings error: %v", err)
		renderSettings(c, http.StatusInternalServerError, s, "Не удалось сохранить настройки")
		return
	}
	c.Redirect(http.StatusFound, settingsBasePath)
}

// ---------- Helpers ----------

func pageIDs(raw []string) []int64 {
	ids := []int64{}
	for _, r := range raw {
		if id, err := strconv.ParseInt(r, 10, 64); err == nil && id > 0 {
			ids = append(ids, id)
		}
	}
	return ids
}

func renderSettings(c *gin.Context, status int, s models.Setting, errMsg string) {
	langs, _ := models.GetAllLangs()
	views := []settingLangView{}
	for _, l := range langs {
		if !l.Status {
			continue
		}
		views = append(views, settingLangView{
			Code: l.Code, Name: l.Name, Flag: l.FlagIcon, Default: l.Code == s.DefaultLang,
			Title: s.Title[l.Code], MetaDescription: s.MetaDescription[l.Code], MetaKeywords: s.MetaKeywords[l.Code],
			WeekShort: s.WeekShort[l.Code], WeekLong: s.WeekLong[l.Code],
			MonthShort: s.MonthShort[l.Code], MonthLong: s.MonthLong[l.Code],
		})
	}

	// the "search" and "sorting" lists offer the page menus
	menus, _ := models.GetAllMenus()
	picked := func(ids []int64, id int64) bool {
		for _, v := range ids {
			if v == id {
				return true
			}
		}
		return false
	}
	search, sorting := []settingOption{}, []settingOption{}
	for _, m := range menus {
		if m.Type != "page" {
			continue
		}
		search = append(search, settingOption{ID: m.ID, Title: menuTitle(m), Selected: picked(s.SearchIDs, m.ID)})
		sorting = append(sorting, settingOption{ID: m.ID, Title: menuTitle(m), Selected: picked(s.SortingIDs, m.ID)})
	}

	data := gin.H{
		"title":          "Настройки",
		"Heading":        "Настройки",
		"globaltype":     "settings",
		"Setting":        s,
		"Langs":          views,
		"SearchOptions":  search,
		"SortingOptions": sorting,
		"Error":          errMsg,
	}

	files := []mediaFile{}
	images, err := models.GetSettingImages(models.SettingsID)
	if err != nil {
		log.Printf("renderSettings images error: %v", err)
	}
	for _, img := range images {
		files = append(files, mediaFile{ID: img.ID, Path: img.Image, Main: img.Main})
	}
	base := fmt.Sprintf("%s/%d", settingsBasePath, models.SettingsID)
	for k, v := range SettingImageStore.MediaData(base, models.SettingsID, files) {
		data[k] = v
	}
	controller.RenderPageWithStatus(c, status, settingsPage, data)
}
