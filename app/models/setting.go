package models

import (
	"DynamicAdmin/config"
	"encoding/json"
)

// SettingsID is the only row of the settings table (site-wide settings).
const SettingsID = 1

// Texts are translated values by language code, e.g. {"uz": "...", "ru": "..."}.
type Texts map[string]string

// Setting holds the site settings.
type Setting struct {
	Title, MetaDescription, MetaKeywords Texts
	WeekShort, WeekLong                  Texts
	MonthShort, MonthLong                Texts
	DefaultLang                          string
	Email                                string
	Status                               bool // true = the site is switched off
	AdminIPs                             string
	BotToken, ChatID                     string
	SearchIDs, SortingIDs                []int64
}

// GetSetting returns the settings, creating the empty row on first use.
func GetSetting() (Setting, error) {
	var s Setting
	if _, err := config.DB.Exec(`INSERT INTO settings (id, title) VALUES ($1, '{}') ON CONFLICT (id) DO NOTHING`, SettingsID); err != nil {
		return s, err
	}

	var title, desc, keys, wShort, wLong, mShort, mLong, search, sorting string
	err := config.DB.QueryRow(`
		SELECT COALESCE(title::text, '{}'), COALESCE(meta_description::text, '{}'), COALESCE(meta_keywords::text, '{}'),
			COALESCE(week_short::text, '{}'), COALESCE(week_long::text, '{}'),
			COALESCE(month_short::text, '{}'), COALESCE(month_long::text, '{}'),
			COALESCE(default_lang, ''), COALESCE(email, ''), status, COALESCE(admin_ips, ''),
			COALESCE(bot_token, ''), COALESCE(chat_id, ''),
			COALESCE(search_ids::text, '[]'), COALESCE(sorting_ids::text, '[]')
		FROM settings WHERE id = $1
	`, SettingsID).Scan(&title, &desc, &keys, &wShort, &wLong, &mShort, &mLong,
		&s.DefaultLang, &s.Email, &s.Status, &s.AdminIPs, &s.BotToken, &s.ChatID, &search, &sorting)
	if err != nil {
		return s, err
	}

	pairs := []struct {
		raw  string
		into *Texts
	}{
		{title, &s.Title}, {desc, &s.MetaDescription}, {keys, &s.MetaKeywords},
		{wShort, &s.WeekShort}, {wLong, &s.WeekLong}, {mShort, &s.MonthShort}, {mLong, &s.MonthLong},
	}
	for _, p := range pairs {
		_ = json.Unmarshal([]byte(p.raw), p.into)
	}
	_ = json.Unmarshal([]byte(search), &s.SearchIDs)
	_ = json.Unmarshal([]byte(sorting), &s.SortingIDs)
	return s, nil
}

// SaveSetting stores the settings and makes DefaultLang the default language.
func SaveSetting(s Setting) error {
	tx, err := config.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	js := func(v any) string {
		b, _ := json.Marshal(v)
		return string(b)
	}
	// no ids -> SQL NULL, not JSON null
	ids := func(v []int64) any {
		if len(v) == 0 {
			return nil
		}
		return js(v)
	}

	_, err = tx.Exec(`
		INSERT INTO settings (id, title, meta_description, meta_keywords, week_short, week_long, month_short, month_long,
			default_lang, email, status, admin_ips, bot_token, chat_id, search_ids, sorting_ids)
		VALUES ($1, $2::jsonb, $3::jsonb, $4::jsonb, $5::jsonb, $6::jsonb, $7::jsonb, $8::jsonb,
			$9, NULLIF($10, ''), $11, NULLIF($12, ''), NULLIF($13, ''), NULLIF($14, ''), $15::jsonb, $16::jsonb)
		ON CONFLICT (id) DO UPDATE SET
			title = EXCLUDED.title, meta_description = EXCLUDED.meta_description, meta_keywords = EXCLUDED.meta_keywords,
			week_short = EXCLUDED.week_short, week_long = EXCLUDED.week_long,
			month_short = EXCLUDED.month_short, month_long = EXCLUDED.month_long,
			default_lang = EXCLUDED.default_lang, email = EXCLUDED.email, status = EXCLUDED.status,
			admin_ips = EXCLUDED.admin_ips, bot_token = EXCLUDED.bot_token, chat_id = EXCLUDED.chat_id,
			search_ids = EXCLUDED.search_ids, sorting_ids = EXCLUDED.sorting_ids, updated_at = NOW()
	`, SettingsID, js(s.Title), js(s.MetaDescription), js(s.MetaKeywords), js(s.WeekShort), js(s.WeekLong),
		js(s.MonthShort), js(s.MonthLong), s.DefaultLang, s.Email, s.Status, s.AdminIPs, s.BotToken, s.ChatID,
		ids(s.SearchIDs), ids(s.SortingIDs))
	if err != nil {
		return err
	}

	if _, err := tx.Exec(`UPDATE langs SET is_default = (code = $1)`, s.DefaultLang); err != nil {
		return err
	}
	return tx.Commit()
}

// LangCodeExists reports whether a language with the code exists.
func LangCodeExists(code string) (bool, error) {
	var ok bool
	err := config.DB.QueryRow(`SELECT EXISTS (SELECT 1 FROM langs WHERE code = $1)`, code).Scan(&ok)
	return ok, err
}
