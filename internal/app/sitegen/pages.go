package sitegen

import (
	"cmp"
	"slices"
	"strings"
	"time"
)

const (
	writingsPrefix    = "writings/"
	writingsIndexPath = writingsPrefix + "index.html"
)

// page pairs a template under site.DirPage with the data it renders with.
type page struct {
	path string
	data pageData
}

// pages lists every page the build renders. It is temporary: once pages are
// discovered from web/content, each page's data will live in its own file.
var pages = []page{
	{
		path: "index.html",
		data: pageData{
			Description: "Creating to Understand",
			CurrentNav:  "home",
		},
	},
	{
		path: writingsIndexPath,
		data: pageData{
			Title:       "Writings",
			Description: "Thoughts and Experiments",
			CurrentNav:  "writings",
		},
	},
	{
		path: "404.html",
		data: pageData{
			Title:       "404",
			Description: "Page not found",
		},
	},
}

func date(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

// pageURL turns a template path relative to site.DirPage into its site URL.
func pageURL(rel string) string {
	return "/" + strings.TrimSuffix(rel, "index.html")
}

// isWriting reports whether rel is a writing post page under site.DirPage.
func isWriting(rel string) bool {
	return strings.HasPrefix(rel, writingsPrefix) && rel != writingsIndexPath
}

// writingsIndex returns all writing pages from ps, ordered newest first.
func writingsIndex(ps []page) []writing {
	var list []writing
	for _, p := range ps {
		if !isWriting(p.path) {
			continue
		}
		list = append(list, writing{
			Title:       p.data.Title,
			Description: p.data.Description,
			URL:         pageURL(p.path),
			Date:        p.data.Date,
		})
	}
	slices.SortFunc(list, func(a, b writing) int {
		if c := b.Date.Compare(a.Date); c != 0 {
			return c
		}
		return cmp.Compare(a.URL, b.URL)
	})
	return list
}
