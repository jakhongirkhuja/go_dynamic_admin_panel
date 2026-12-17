package admin

import (
	"DynamicAdmin/app/models"
	"log"

	"github.com/gin-gonic/gin"
)

// Settings-driven form fields, shared by page sections and content.
// "relation" fields are not handled here (see buildRelationViews / parseSectionRelations).

// buildFieldViews splits the settings into one field list per language and one common list.
func buildFieldViews(langs []models.Lang, settings []models.MenuSettingInput,
	tr map[string]map[string]string, common map[string]string) ([]menuLangView, []menuFieldView) {

	langViews := []menuLangView{}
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
		langViews = append(langViews, lv)
	}

	commonViews := []menuFieldView{}
	for _, s := range settings {
		if !s.IsTranslatable && s.Type != "relation" {
			commonViews = append(commonViews, menuFieldView{
				Label: s.Label, Name: s.Key, Type: s.Type, Options: s.Options, Value: common[s.Key],
			})
		}
	}
	return langViews, commonViews
}

// parseFields reads translations[<locale>][<key>] and the common fields named in the settings.
func parseFields(c *gin.Context, settings []models.MenuSettingInput) (map[string]map[string]string, map[string]string) {
	tr := map[string]map[string]string{}
	common := map[string]string{}

	langs, err := models.GetAllLangs()
	if err != nil {
		log.Printf("parseFields langs error: %v", err)
	}

	for _, s := range settings {
		if s.Type == "relation" {
			continue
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
