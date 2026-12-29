package sitegen

import (
	"encoding/xml"
	"strings"
	"testing"
	"time"
)

func TestRenderFeed(t *testing.T) {
	now := time.Date(2030, time.June, 1, 12, 0, 0, 0, time.UTC)
	writings := []writing{
		{
			Title:       "Ticks & Latency",
			Description: "Notes on <1ms processing",
			URL:         "/writings/ticks/",
			Date:        date(2026, time.December, 28),
		},
		{
			Title: "First Post",
			URL:   "/writings/first/",
			Date:  date(2025, time.March, 1),
		},
	}

	raw, err := renderFeed(writings, now)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.HasPrefix(string(raw), xml.Header) {
		t.Errorf("feed missing XML header: %q", raw)
	}

	var got atomFeed
	if err := xml.Unmarshal(raw, &got); err != nil {
		t.Fatalf("feed is not valid XML: %v\n%s", err, raw)
	}

	if got.ID != feedID {
		t.Errorf("ID = %q, want %q", got.ID, feedID)
	}
	if got.Updated != "2026-12-28T00:00:00Z" {
		t.Errorf("Updated = %q, want %q", got.Updated, "2026-12-28T00:00:00Z")
	}
	if want := "© 2016-2030 Luis Victoria. All rights reserved."; got.Rights != want {
		t.Errorf("Rights = %q, want %q", got.Rights, want)
	}
	if got.Generator.URI != generatorURI || got.Generator.Name != "sitegen" {
		t.Errorf("Generator = %+v, want URI %q and Name %q", got.Generator, generatorURI, "sitegen")
	}
	if len(got.Entries) != 2 {
		t.Fatalf("len(Entries) = %d, want 2", len(got.Entries))
	}

	first := got.Entries[0]
	if first.Title != "Ticks & Latency" || first.Summary != "Notes on <1ms processing" {
		t.Errorf("Entries[0] title/summary = %q / %q", first.Title, first.Summary)
	}
	if first.ID != "https://luis.vi/writings/ticks/" || first.Link.Href != "https://luis.vi/writings/ticks/" {
		t.Errorf("Entries[0] ID/Href = %q / %q", first.ID, first.Link.Href)
	}
	if first.Published != "2026-12-28T00:00:00Z" || first.Updated != "2026-12-28T00:00:00Z" {
		t.Errorf("Entries[0] Published/Updated = %q / %q", first.Published, first.Updated)
	}

	second := got.Entries[1]
	if second.Summary != "" {
		t.Errorf("Entries[1] Summary = %q, want empty", second.Summary)
	}
}

func TestRenderFeedEmpty(t *testing.T) {
	now := time.Date(2030, time.June, 1, 12, 30, 0, 0, time.UTC)

	raw, err := renderFeed(nil, now)
	if err != nil {
		t.Fatal(err)
	}

	var got atomFeed
	if err := xml.Unmarshal(raw, &got); err != nil {
		t.Fatalf("empty feed is not valid XML: %v\n%s", err, raw)
	}
	if got.Updated != "2030-06-01T12:30:00Z" {
		t.Errorf("Updated = %q, want %q", got.Updated, "2030-06-01T12:30:00Z")
	}
	if len(got.Entries) != 0 {
		t.Errorf("len(Entries) = %d, want 0", len(got.Entries))
	}
}
