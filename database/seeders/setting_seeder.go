package seeders

import (
	"DynamicAdmin/config"
	"log"
)

// seedSettings creates the site settings row (uz, ru and en texts). On an existing row it only adds the
// languages that are missing in each field: texts that are already there are never changed.
func seedSettings() {
	_, err := config.DB.Exec(`
		INSERT INTO settings (id, title, meta_description, meta_keywords, week_short, week_long, month_short, month_long, default_lang, status)
		VALUES (1,
			'{"uz": "ProEnd", "ru": "ProEnd", "en": "ProEnd"}',
			'{"uz": "ProEnd", "ru": "ProEnd", "en": "ProEnd"}',
			'{"uz": "ProEnd, ProEnd", "ru": "ProEnd, ProEnd", "en": "ProEnd, ProEnd"}',
			'{"uz": "Yak, Dush, Sesh, Chor, Pay, Jum, Shan",
			  "ru": "Вс, Пн, Вт, Ср, Чт, Пт, Сб",
			  "en": "Sun, Mon, Tue, Wed, Thu, Fri, Sat"}',
			'{"uz": "Yakshanba, Dushanba, Seshanba, Chorshanba, Payshanba, Juma, Shanba",
			  "ru": "Воскресенье, Понедельник, Вторник, Среда, Четверг, Пятница, Суббота",
			  "en": "Sunday, Monday, Tuesday, Wednesday, Thursday, Friday, Saturday"}',
			'{"uz": "Yan, Fev, Mar, Apr, May, Iyn, Iyl, Avg, Sen, Okt, Noy, Dek",
			  "ru": "Янв, Фев, Мар, Апр, Май, Июн, Июл, Авг, Сен, Окт, Ноя, Дек",
			  "en": "Jan, Feb, Mar, Apr, May, Jun, Jul, Aug, Sep, Oct, Nov, Dec"}',
			'{"uz": "Yanvar, Fevral, Mart, Aprel, May, Iyun, Iyul, Avgust, Sentyabr, Oktyabr, Noyabr, Dekabr",
			  "ru": "Январь, Февраль, Март, Апрель, Май, Июнь, Июль, Август, Сентябрь, Октябрь, Ноябрь, Декабрь",
			  "en": "January, February, March, April, May, June, July, August, September, October, November, December"}',
			'uz', FALSE)
		ON CONFLICT (id) DO UPDATE SET
			title            = EXCLUDED.title || COALESCE(settings.title, '{}'::jsonb),
			meta_description = EXCLUDED.meta_description || COALESCE(settings.meta_description, '{}'::jsonb),
			meta_keywords    = EXCLUDED.meta_keywords || COALESCE(settings.meta_keywords, '{}'::jsonb),
			week_short       = EXCLUDED.week_short || COALESCE(settings.week_short, '{}'::jsonb),
			week_long        = EXCLUDED.week_long || COALESCE(settings.week_long, '{}'::jsonb),
			month_short      = EXCLUDED.month_short || COALESCE(settings.month_short, '{}'::jsonb),
			month_long       = EXCLUDED.month_long || COALESCE(settings.month_long, '{}'::jsonb),
			default_lang     = COALESCE(settings.default_lang, EXCLUDED.default_lang)`)
	if err != nil {
		log.Fatalf("Failed to seed settings: %v", err)
	}
	if _, err := config.DB.Exec("SELECT setval(pg_get_serial_sequence('settings', 'id'), (SELECT MAX(id) FROM settings))"); err != nil {
		log.Fatalf("Failed to reset settings sequence: %v", err)
	}
}
