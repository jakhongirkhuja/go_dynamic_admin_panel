package helpers

import (
	"fmt"
	"html/template"
	"sort"
)

// DefaultLocale is used by SectionValue when no locale is passed.
const DefaultLocale = "uz"

// FuncMap returns the functions available inside HTML templates.
func FuncMap() template.FuncMap {
	return template.FuncMap{
		"sectionValue": SectionValue,
		"SectionValue": SectionValue,
		"menuItemArgs": MenuItemArgs,
		"t":            func(key string) string { return key }, // replaced per request with the admin language
	}
}

// SectionValue is the Go version of the PHP sectionValue() helper for menus.data:
//
//	{"translation": {"uz": {"title": "..."}, "ru": {...}}, "<common key>": "<value>"}
//
// Usage in a template: {{ sectionValue .Data "title" }}                 -> uz
//
//	{{ sectionValue .Data "title" "" "ru" }}        -> ru, "" if missing
//
// With an explicit locale only that locale is used; if it has no value, def is returned.
// Without a locale the default locale (uz) is tried, then "en", then any other language.
// If the key is not translated at all, a root-level value (common field) is used.
func SectionValue(item map[string]any, key string, args ...any) any {
	var def any = ""
	locale := ""
	if len(args) > 0 {
		def = args[0]
	}
	if len(args) > 1 {
		locale, _ = args[1].(string)
	}

	translations, _ := item["translation"].(map[string]any)

	if locale != "" {
		if v, ok := translationValue(translations, locale, key); ok {
			return v
		}
		return def
	}

	// no locale given: default locale -> en -> first available language
	order := []string{DefaultLocale, "en"}
	codes := make([]string, 0, len(translations))
	for code := range translations {
		codes = append(codes, code)
	}
	sort.Strings(codes)
	order = append(order, codes...)
	for _, code := range order {
		if v, ok := translationValue(translations, code, key); ok {
			return v
		}
	}

	// common (non-translatable) value stored at the root
	if v, ok := item[key]; ok && v != nil && fmt.Sprint(v) != "" {
		return v
	}
	return def
}

func translationValue(translations map[string]any, locale, key string) (any, bool) {
	fields, ok := translations[locale].(map[string]any)
	if !ok {
		return nil, false
	}
	v, ok := fields[key]
	if !ok || v == nil || fmt.Sprint(v) == "" {
		return nil, false
	}
	return v, true
}

// MenuItemArgs bundles the arguments of the recursive sidebar item template
// (templates accept a single value): {{ template "admin/components/menu-item" (menuItemArgs . $path $slug) }}
func MenuItemArgs(menu any, currentPath, slug string) map[string]any {
	return map[string]any{"Menu": menu, "CurrentPath": currentPath, "Slug": slug}
}
