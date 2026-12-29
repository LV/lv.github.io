package sitegen

import (
	"html/template"
	"path"
	"testing"
	"testing/fstest"
	"time"

	"github.com/LV/lv.github.io/internal/pkg/site"
)

func TestYearsBetween(t *testing.T) {
	from := mustParse(t, "1998-12-04T15:12:00-04:00")

	tests := []struct {
		name string
		to   string
		want int
	}{
		{"before this year's birthday", "2026-11-11T00:00:00Z", 27},
		{"one minute before", "2026-12-04T19:11:00Z", 27},
		{"exact moment", "2026-12-04T19:12:00Z", 28},
		{"new year in UTC, still Dec 31 in AST", "2027-01-01T02:00:00Z", 28},
		{"birth moment", "1998-12-04T19:12:00Z", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := yearsBetween(from, mustParse(t, tt.to)); got != tt.want {
				t.Errorf("yearsBetween(%s, %s) = %d, want %d", from, tt.to, got, tt.want)
			}
		})
	}
}

func mustParse(t *testing.T, ts string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, ts)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

func TestYearsSince(t *testing.T) {
	now := mustParse(t, "2026-11-11T00:00:00Z")
	yearsSince, ok := templateFuncs(fstest.MapFS{}, now)["yearsSince"].(func(string) (int, error))
	if !ok {
		t.Fatal("templateFuncs has no yearsSince of type func(string) (int, error)")
	}

	if got, err := yearsSince("1998-12-04T15:12:00-04:00"); err != nil || got != 27 {
		t.Errorf("yearsSince(valid) = %d, %v; want 27, nil", got, err)
	}
	if _, err := yearsSince("1998-12-04 15:12"); err == nil {
		t.Error("yearsSince(malformed) returned no error")
	}
}

func TestStyle(t *testing.T) {
	fsys := fstest.MapFS{
		path.Join(site.DirStyle, "reset.css"): {Data: []byte("/* header */\nbody { margin: 0; }")},
	}
	style, ok := templateFuncs(fsys, time.Time{})["style"].(func(string) (template.CSS, error))
	if !ok {
		t.Fatal("templateFuncs has no style of type func(string) (template.CSS, error)")
	}

	got, err := style("reset.css")
	if err != nil || got != "body { margin: 0; }" {
		t.Errorf("style(reset.css) = %q, %v; want %q, nil", got, err, "body { margin: 0; }")
	}
	if _, err := style("missing.css"); err == nil {
		t.Error("style(missing.css) returned no error")
	}
}

func TestStripCSSComments(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "standalone and multiline comments",
			in:   "/* top */\n\n/* line 1\n   line 2 */\n\n:root {\n    /* inside */\n    color: black;\n}",
			want: ":root {\n    color: black;\n}",
		},
		{
			name: "inline comment",
			in:   "p { color: /* accent */ black; }",
			want: "p { color:  black; }",
		},
		{
			name: "preserves comment-like text in strings",
			in:   `a::before { content: "/* keep */"; font-family: '/* also keep */'; }`,
			want: `a::before { content: "/* keep */"; font-family: '/* also keep */'; }`,
		},
		{
			name: "preserves escaped quotes in strings",
			in:   `a::before { content: "\"/* keep */\""; }`,
			want: `a::before { content: "\"/* keep */\""; }`,
		},
		{
			name: "unclosed comment",
			in:   "p { margin: 0; }\n/* unclosed",
			want: "p { margin: 0; }\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := stripCSSComments(tt.in); got != tt.want {
				t.Errorf("stripCSSComments(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
