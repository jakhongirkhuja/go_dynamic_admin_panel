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

// The admin interface languages. They are independent of the content languages of the site (langs table).
type AdminLang struct {
	Code string
	Name string
}

// AdminLanguages lists the interface languages in the order of the header dropdown.
var AdminLanguages = []AdminLang{
	{"ru", "Русский"},
	{"uz", "O‘zbekcha"},
	{"en", "English"},
}

// AdminLocaleCookie is the cookie that keeps the chosen interface language (admin only).
const AdminLocaleCookie = "admin_locale"

// DefaultAdminLocale is used until the user chooses a language.
const DefaultAdminLocale = "ru"

var (
	translations map[string]map[string]string
	loadOnce     sync.Once
)

// NormalizeAdminLocale returns code when it is an interface language, otherwise the default.
func NormalizeAdminLocale(code string) string {
	for _, l := range AdminLanguages {
		if l.Code == code {
			return code
		}
	}
	return DefaultAdminLocale
}

// AdminLocaleLabel is the name of the language as written in the header.
func AdminLocaleLabel(code string) string {
	for _, l := range AdminLanguages {
		if l.Code == code {
			return l.Name
		}
	}
	return code
}

// T translates a key (the original text) into the locale. Without a translation the key itself is shown.
func T(locale, key string) string {
	loadOnce.Do(loadTranslations)
	if v, ok := translations[locale][key]; ok && v != "" {
		return v
	}
	// "Message: details" (for example "Duplicate key name found: price"): translate the fixed part
	if i := strings.Index(key, ": "); i > 0 {
		if v, ok := translations[locale][key[:i]]; ok && v != "" {
			return v + key[i:]
		}
	}
	return key
}

// loadTranslations reads lang/<code>.json (the Laravel lang files plus a few extra texts).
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

// SetAdminLocaleCookie saves the interface language in the browser (one year, this site only).
func SetAdminLocaleCookie(c *gin.Context, locale string) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(AdminLocaleCookie, locale, 365*24*60*60, "/", "", false, true)
}

// mediaMessages are the texts of the upload window (key used by media-modal.js -> original English text).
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

// MediaMessages returns the upload window texts in the locale.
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

// WidgetMessagesJSON is the JSON of the translations whose key is an English phrase. The select2, calendar and
// editor widgets look their texts up there (see widget-translations.html).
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
