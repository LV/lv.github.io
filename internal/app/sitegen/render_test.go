package sitegen

import (
	"os"
	"path"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/LV/lv.github.io/internal/pkg/site"
)

func TestRenderPage(t *testing.T) {
	fsys := fstest.MapFS{
		path.Join(site.DirLayout, "base.html"): {Data: []byte(`<style>{{style "a.css"}}{{if .Post}}{{style "post.css"}}{{end}}</style><title>{{.Title}}</title>{{if .Math}}M{{end}}{{if .Code}}C{{end}}{{if .Mermaid}}D{{end}}{{template "content" .}} {{year}}`)},
		path.Join(site.DirStyle, "a.css"):      {Data: []byte(`body { color: black; }`)},
		path.Join(site.DirStyle, "post.css"):   {Data: []byte(`pre { padding: 1em; }`)},
		path.Join(site.DirPage, "a.html"):      {Data: []byte(`{{define "content"}}A{{end}}`)},
		path.Join(site.DirPage, "sub/b.html"):  {Data: []byte(`{{define "content"}}B{{end}}`)},
	}
	now := time.Date(2030, time.June, 1, 0, 0, 0, 0, time.UTC)

	layout, err := parseBaseLayout(fsys, templateFuncs(fsys, now))
	if err != nil {
		t.Fatal(err)
	}

	outDir := t.TempDir()
	tests := []struct {
		rel  string
		data pageData
		want string
	}{
		{"a.html", pageData{Title: "One"}, "<style>body { color: black; }</style><title>One</title>A 2030"},
		{"sub/b.html", pageData{Title: "Two", Post: true, Math: true, Code: true, Mermaid: true}, "<style>body { color: black; }pre { padding: 1em; }</style><title>Two</title>MCDB 2030"},
	}

	// Render every page from the same layout first, then check them, so a page
	// leaking into the layout would show up in a later page's output.
	for _, tt := range tests {
		if err := renderPage(layout, fsys, outDir, tt.rel, tt.data); err != nil {
			t.Fatalf("renderPage(%q): %v", tt.rel, err)
		}
	}
	for _, tt := range tests {
		if got := readFile(t, filepath.Join(outDir, tt.rel)); got != tt.want {
			t.Errorf("%s = %q, want %q", tt.rel, got, tt.want)
		}
	}
}

func readFile(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
