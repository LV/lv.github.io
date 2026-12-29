package sitegen

import (
	"html/template"
	"io/fs"
	"path"
	"strings"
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

		// style reads a stylesheet under site.DirStyle, strips /* ... */
		// comments, and returns it as trusted CSS for inlining inside <style>.
		"style": func(name string) (template.CSS, error) {
			data, err := fs.ReadFile(fsys, path.Join(site.DirStyle, name))
			if err != nil {
				return "", err
			}
			return template.CSS(stripCSSComments(string(data))), nil
		},
	}
}

// stripCSSComments removes /* ... */ comments from css while preserving string
// literals and dropping lines that only contained comments.
func stripCSSComments(css string) string {
	out := make([]byte, 0, len(css))
	var quote byte

	for i := 0; i < len(css); i++ {
		ch := css[i]
		if quote != 0 {
			out = append(out, ch)
			if ch == '\\' && i+1 < len(css) {
				i++
				out = append(out, css[i])
			} else if ch == quote {
				quote = 0
			}
			continue
		}

		if ch == '"' || ch == '\'' {
			quote = ch
			out = append(out, ch)
			continue
		}

		if ch == '/' && i+1 < len(css) && css[i+1] == '*' {
			end := strings.Index(css[i+2:], "*/")
			if end < 0 {
				break
			}
			i += 2 + end + 1 // index of closing '/'

			// If the comment was the only content on its line, drop the
			// indentation before it and the line break after it.
			lineStart := len(out)
			for lineStart > 0 && (out[lineStart-1] == ' ' || out[lineStart-1] == '\t') {
				lineStart--
			}
			j := i + 1
			for j < len(css) && (css[j] == ' ' || css[j] == '\t') {
				j++
			}
			onlyOnLine := (lineStart == 0 || out[lineStart-1] == '\n') &&
				(j == len(css) || css[j] == '\n' || css[j] == '\r')
			if onlyOnLine {
				out = out[:lineStart]
				if j < len(css) && css[j] == '\r' && j+1 < len(css) && css[j+1] == '\n' {
					j++
				}
				if j < len(css) {
					i = j // consume line break
				} else {
					i = j - 1
				}
			}
			continue
		}

		out = append(out, ch)
	}

	return strings.TrimLeft(string(out), "\r\n")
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
