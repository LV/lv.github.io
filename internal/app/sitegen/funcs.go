package sitegen

import (
	"html/template"
	"io/fs"
	"path"
	"time"

	"github.com/LV/lv.github.io/internal/pkg/site"
)

// templateFuncs returns the functions every template can call. They all read
// from fsys and see the same now, so every page in one build agrees on the
// date and styles.
func templateFuncs(fsys fs.FS, now time.Time) template.FuncMap {
	return template.FuncMap{
		"year": func() int { return now.Year() },

		// yearsSince returns how many full years have passed since ts (RFC 3339).
		"yearsSince": func(ts string) (int, error) {
			t, err := time.Parse(time.RFC3339, ts)
			if err != nil {
				return 0, err
			}
			return yearsBetween(t, now), nil
		},

		// style reads a stylesheet under site.DirStyle and returns it as
		// trusted CSS for inlining inside a <style> tag.
		"style": func(name string) (template.CSS, error) {
			data, err := fs.ReadFile(fsys, path.Join(site.DirStyle, name))
			if err != nil {
				return "", err
			}
			return template.CSS(data), nil
		},
	}
}

// yearsBetween counts the full years between from and to. It uses from's time
// zone for the calendar, so each year ends at the exact anniversary moment.
func yearsBetween(from, to time.Time) int {
	to = to.In(from.Location())
	years := to.Year() - from.Year()
	if to.Before(from.AddDate(years, 0, 0)) {
		years-- // this year's anniversary hasn't happened yet
	}
	return years
}
