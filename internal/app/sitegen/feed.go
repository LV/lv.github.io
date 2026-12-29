package sitegen

import (
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const (
	siteOrigin   = "https://luis.vi"
	feedFilename = "feed.atom"
	feedID       = "tag:luis.vi,2024"
	generatorURI = "https://github.com/LV/lv.github.io/tree/master/internal/app/sitegen"
)

type atomFeed struct {
	XMLName   xml.Name      `xml:"http://www.w3.org/2005/Atom feed"`
	Title     atomText      `xml:"title"`
	Subtitle  atomText      `xml:"subtitle"`
	Updated   string        `xml:"updated"`
	ID        string        `xml:"id"`
	Links     []atomLink    `xml:"link"`
	Rights    string        `xml:"rights"`
	Generator atomGenerator `xml:"generator"`
	Author    atomAuthor    `xml:"author"`
	Logo      string        `xml:"logo"`
	Entries   []atomEntry   `xml:"entry"`
}

type atomText struct {
	Type string `xml:"type,attr,omitempty"`
	Body string `xml:",chardata"`
}

type atomLink struct {
	Rel  string `xml:"rel,attr"`
	Type string `xml:"type,attr"`
	Href string `xml:"href,attr"`
}

type atomGenerator struct {
	URI  string `xml:"uri,attr"`
	Name string `xml:",chardata"`
}

type atomAuthor struct {
	Name  string `xml:"name"`
	Email string `xml:"email"`
	URI   string `xml:"uri"`
}

type atomEntry struct {
	Title     string   `xml:"title"`
	Link      atomLink `xml:"link"`
	ID        string   `xml:"id"`
	Published string   `xml:"published,omitempty"`
	Updated   string   `xml:"updated"`
	Summary   string   `xml:"summary,omitempty"`
}

// renderFeed builds the Atom 1.0 XML document for writings (expected newest
// first). The feed's <updated> timestamp uses the latest writing's date,
// falling back to now when there are no writings.
func renderFeed(writings []writing, now time.Time) ([]byte, error) {
	updated := now.UTC()
	if len(writings) > 0 && !writings[0].Date.IsZero() {
		updated = writings[0].Date.UTC()
	}

	entries := make([]atomEntry, 0, len(writings))
	for _, w := range writings {
		entryURL := siteOrigin + w.URL
		entryTime := updated
		var published string
		if !w.Date.IsZero() {
			entryTime = w.Date.UTC()
			published = entryTime.Format(time.RFC3339)
		}
		entries = append(entries, atomEntry{
			Title: w.Title,
			Link: atomLink{
				Rel:  "alternate",
				Type: "text/html",
				Href: entryURL,
			},
			ID:        entryURL,
			Published: published,
			Updated:   entryTime.Format(time.RFC3339),
			Summary:   w.Description,
		})
	}

	feed := atomFeed{
		Title:    atomText{Type: "text", Body: "Luis Victoria"},
		Subtitle: atomText{Type: "text", Body: "Creating to Understand"},
		Updated:  updated.Format(time.RFC3339),
		ID:       feedID,
		Links: []atomLink{
			{Rel: "alternate", Type: "text/html", Href: siteOrigin},
			{Rel: "self", Type: "application/atom+xml", Href: siteOrigin + "/" + feedFilename},
		},
		Rights:    fmt.Sprintf("© 2016-%d Luis Victoria. All rights reserved.", now.Year()),
		Generator: atomGenerator{URI: generatorURI, Name: "sitegen"},
		Author: atomAuthor{
			Name:  "Luis Victoria",
			Email: "v@luis.vi",
			URI:   siteOrigin,
		},
		Logo:    siteOrigin + "/favicon.ico",
		Entries: entries,
	}

	body, err := xml.MarshalIndent(feed, "", "  ")
	if err != nil {
		return nil, err
	}
	out := make([]byte, 0, len(xml.Header)+len(body)+1)
	out = append(out, xml.Header...)
	out = append(out, body...)
	out = append(out, '\n')
	return out, nil
}

// writeFeed generates outDir/feed.atom from writings and now.
func writeFeed(outDir string, writings []writing, now time.Time) error {
	data, err := renderFeed(writings, now)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(outDir, feedFilename), data, permFile)
}
