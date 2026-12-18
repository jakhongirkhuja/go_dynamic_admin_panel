package helpers

import (
	"fmt"
	"html/template"
	"sort"
)

const DefaultLocale = "uz"

func FuncMap() template.FuncMap {
	return template.FuncMap{
		"sectionValue": SectionValue,
		"SectionValue": SectionValue,
		"menuItemArgs": MenuItemArgs,
		"t":            func(key string) string { return key },
	}
}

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

func MenuItemArgs(menu any, currentPath, slug string) map[string]any {
	return map[string]any{"Menu": menu, "CurrentPath": currentPath, "Slug": slug}
}
