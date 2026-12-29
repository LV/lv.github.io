package sitegen

import (
	"slices"
	"testing"
	"time"
)

func TestPageURL(t *testing.T) {
	tests := []struct {
		rel  string
		want string
	}{
		{"index.html", "/"},
		{"writings/index.html", "/writings/"},
		{"writings/test/index.html", "/writings/test/"},
		{"writings/note.html", "/writings/note.html"},
	}

	for _, tt := range tests {
		if got := pageURL(tt.rel); got != tt.want {
			t.Errorf("pageURL(%q) = %q, want %q", tt.rel, got, tt.want)
		}
	}
}

func TestIsWriting(t *testing.T) {
	tests := []struct {
		rel  string
		want bool
	}{
		{"index.html", false},
		{"404.html", false},
		{"writings/index.html", false},
		{"writings/test/index.html", true},
		{"writings/note.html", true},
	}

	for _, tt := range tests {
		if got := isWriting(tt.rel); got != tt.want {
			t.Errorf("isWriting(%q) = %v, want %v", tt.rel, got, tt.want)
		}
	}
}

func TestWritingsIndex(t *testing.T) {
	input := []page{
		{path: "index.html", data: pageData{Title: "Home"}},
		{path: "writings/index.html", data: pageData{Title: "Writings"}},
		{path: "writings/older/index.html", data: pageData{Title: "Older", Date: date(2025, time.March, 1)}},
		{path: "writings/b-same-day/index.html", data: pageData{Title: "B", Date: date(2026, time.June, 10)}},
		{path: "writings/a-same-day/index.html", data: pageData{Title: "A", Date: date(2026, time.June, 10)}},
		{path: "writings/newest/index.html", data: pageData{Title: "Newest", Description: "Latest notes", Date: date(2026, time.December, 28)}},
	}

	want := []writing{
		{Title: "Newest", Description: "Latest notes", URL: "/writings/newest/", Date: date(2026, time.December, 28)},
		{Title: "A", URL: "/writings/a-same-day/", Date: date(2026, time.June, 10)},
		{Title: "B", URL: "/writings/b-same-day/", Date: date(2026, time.June, 10)},
		{Title: "Older", URL: "/writings/older/", Date: date(2025, time.March, 1)},
	}

	got := writingsIndex(input)
	if !slices.Equal(got, want) {
		t.Errorf("writingsIndex() =\n%#v\nwant:\n%#v", got, want)
	}
}

func TestWritingsIndexEmpty(t *testing.T) {
	input := []page{
		{path: "index.html"},
		{path: "writings/index.html"},
	}

	if got := writingsIndex(input); len(got) != 0 {
		t.Errorf("writingsIndex() = %#v, want empty", got)
	}
}
