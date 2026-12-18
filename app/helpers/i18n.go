package helpers

import (
	"net/http"

	"encoding/json"
	"github.com/gin-gonic/gin"
	"log"
	"os"
	"strings"
	"sync"
	"unicode"
)

type AdminLang struct {
	Code string
	Name string
}

var AdminLanguages = []AdminLang{
	{"ru", "Русский"},
	{"uz", "O‘zbekcha"},
	{"en", "English"},
}

const AdminLocaleCookie = "admin_locale"

const DefaultAdminLocale = "ru"

var (
	translations map[string]map[string]string
	loadOnce     sync.Once
)

func NormalizeAdminLocale(code string) string {
	for _, l := range AdminLanguages {
		if l.Code == code {
			return code
		}
	}
	return DefaultAdminLocale
}

func AdminLocaleLabel(code string) string {
	for _, l := range AdminLanguages {
		if l.Code == code {
			return l.Name
		}
	}
	return code
}

func T(locale, key string) string {
	loadOnce.Do(loadTranslations)
	if v, ok := translations[locale][key]; ok && v != "" {
		return v
	}
	if i := strings.Index(key, ": "); i > 0 {
		if v, ok := translations[locale][key[:i]]; ok && v != "" {
			return v + key[i:]
		}
	}
	return key
}

func loadTranslations() {
	translations = map[string]map[string]string{}
	for _, l := range AdminLanguages {
		raw, err := os.ReadFile("lang/" + l.Code + ".json")
		if err != nil {
			log.Printf("translations: %v", err)
			continue
		}
		m := map[string]string{}
		if err := json.Unmarshal(raw, &m); err != nil {
			log.Printf("translations (%s): %v", l.Code, err)
			continue
		}
		translations[l.Code] = m
	}
}

func SetAdminLocaleCookie(c *gin.Context, locale string) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(AdminLocaleCookie, locale, 365*24*60*60, "/", "", false, true)
}

var mediaMessages = map[string]string{
	"format": "Unsupported format: :name.", "size": "File is too large: :name.",
	"duplicate":         "A file named :name is already added.",
	"batchSize":         "These files exceed the total upload limit. Remove some files before adding more.",
	"count":             "You can add up to :count files before saving.",
	"uploadError":       "Could not upload :name. Retry or remove this file.",
	"deleteError":       "Could not delete the files. They have been kept in the list.",
	"mainError":         "Could not change the main image. The previous image is still selected.",
	"orderError":        "Could not save the order. The previous order has been restored.",
	"orderPendingError": "Files uploaded, but their order could not be saved. Retry saving order.",
	"connectionError":   "The connection failed. Please try again.",
	"sessionError":      "Your session expired. Reload this page before trying again.",
	"selected":          ":selected selected · :total files", "uploading": "Uploading :name…", "processing": "Processing :name…",
	"complete": "Uploads complete.", "queued": "Waiting to upload", "failed": "Upload failed",
	"saved": "Saved", "pending": "Will upload when you save",
	"wait":        "Wait for uploads to finish, then retry or remove failed files before saving.",
	"waitChanges": "Wait for the current action to finish before saving.",
	"saving":      "Saving changes…", "deleteOne": "Delete :name?", "deleteSelected": "Delete the :count selected files?",
	"deleteAll": "Delete all :count files?", "deleteNotice": "This action cannot be undone.",
	"unsavedNotice": "These files will be removed from this form.",
	"keyboardMove":  "Use Alt + arrow keys to move this file.",
}

func MediaMessages(locale string) map[string]string {
	out := make(map[string]string, len(mediaMessages))
	for key, text := range mediaMessages {
		out[key] = T(locale, text)
	}
	return out
}

var (
	widgetJSON   = map[string]string{}
	widgetJSONMu sync.Mutex
)

func WidgetMessagesJSON(locale string) string {
	loadOnce.Do(loadTranslations)
	widgetJSONMu.Lock()
	defer widgetJSONMu.Unlock()
	if s, ok := widgetJSON[locale]; ok {
		return s
	}
	m := map[string]string{}
	for key, text := range translations[locale] {
		if strings.IndexFunc(key, func(r rune) bool { return unicode.Is(unicode.Cyrillic, r) }) < 0 {
			m[key] = text
		}
	}
	raw, _ := json.Marshal(m)
	widgetJSON[locale] = string(raw)
	return widgetJSON[locale]
}
