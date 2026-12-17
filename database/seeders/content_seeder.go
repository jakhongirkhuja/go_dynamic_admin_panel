package seeders

import (
	"DynamicAdmin/config"
	_ "embed"
	"encoding/json"
	"log"
)

//go:embed data/countries.json
var countriesJSON []byte

type contentField struct {
	key, label   string
	translatable bool
}

// seedContentSettings creates the fields of the "list" and "country" categories.
func seedContentSettings() {
	categories := map[string][]contentField{
		"list": {
			{"title", "Title", true},
			{"key", "Key", false},
		},
		"country": {
			{"title", "Title", true},
			{"key", "Key", false},
			{"phonecode", "Phone Code", false},
			{"phonemask", "Phone Mask", false},
			{"iso", "ISO", false},
		},
	}

	for category, fields := range categories {
		var count int
		if err := config.DB.QueryRow(`SELECT COUNT(*) FROM content_settings WHERE category = $1`, category).Scan(&count); err != nil {
			log.Fatalf("Failed to count content_settings: %v", err)
		}
		if count > 0 {
			continue // keep the fields that are already configured
		}
		for i, f := range fields {
			_, err := config.DB.Exec(`
				INSERT INTO content_settings (category, key, label, type, required, is_translatable, sort_order)
				VALUES ($1, $2, $3, 'text', TRUE, $4, $5)
			`, category, f.key, f.label, f.translatable, i+1)
			if err != nil {
				log.Fatalf("Failed to seed content_settings: %v", err)
			}
		}
	}
}

// seedCountries fills the "country" category (names sorted by the English title in the data file).
func seedCountries() {
	var count int
	if err := config.DB.QueryRow(`SELECT COUNT(*) FROM contents WHERE category = 'country'`).Scan(&count); err != nil {
		log.Fatalf("Failed to count countries: %v", err)
	}
	if count > 0 {
		return
	}

	var countries []struct {
		ISO       string `json:"iso"`
		Phonecode string `json:"phonecode"`
		Phonemask string `json:"phonemask"`
		EN        string `json:"en"`
		RU        string `json:"ru"`
		UZ        string `json:"uz"`
	}
	if err := json.Unmarshal(countriesJSON, &countries); err != nil {
		log.Fatalf("Failed to read countries.json: %v", err)
	}

	tx, err := config.DB.Begin()
	if err != nil {
		log.Fatalf("Failed to seed countries: %v", err)
	}
	defer tx.Rollback()

	for i, c := range countries {
		data, err := json.Marshal(map[string]any{
			"translation": map[string]any{
				"uz": map[string]string{"title": c.UZ},
				"ru": map[string]string{"title": c.RU},
				"en": map[string]string{"title": c.EN},
			},
			"iso":       c.ISO,
			"phonecode": c.Phonecode,
			"phonemask": c.Phonemask,
		})
		if err != nil {
			log.Fatalf("Failed to seed countries: %v", err)
		}
		if _, err := tx.Exec(`INSERT INTO contents (category, sort_order, data) VALUES ('country', $1, $2::jsonb)`, i+1, string(data)); err != nil {
			log.Fatalf("Failed to seed countries: %v", err)
		}
	}
	if err := tx.Commit(); err != nil {
		log.Fatalf("Failed to seed countries: %v", err)
	}
}
