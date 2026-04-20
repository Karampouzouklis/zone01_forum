package templates

import (
	"html/template"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

const templatesDir = "web/templates"

var athens *time.Location

func init() {
	var err error
	athens, err = time.LoadLocation("Europe/Athens")
	if err != nil {
		athens = time.UTC
	}
}

var funcMap = template.FuncMap{
	"fmtTime": func(t time.Time) string {
		return t.In(athens).Format("02 Jan 2006 15:04")
	},
	"fmtDate": func(t time.Time) string {
		return t.In(athens).Format("02 Jan 2006")
	},
	"excerpt": func(s string, max int) string {
		s = strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
		if max <= 0 || len(s) <= max {
			return s
		}
		if max > 1 {
			return strings.TrimSpace(s[:max-1]) + "…"
		}
		return "…"
	},
}

// Render executes a named template with the given data.
// It always includes base.html as the layout.
func Render(w http.ResponseWriter, status int, page string, data any) {
	files := []string{
		filepath.Join(templatesDir, "base.html"),
		filepath.Join(templatesDir, "admin_layout.html"),
		filepath.Join(templatesDir, "moderator_layout.html"),
		filepath.Join(templatesDir, "user_layout.html"),
		filepath.Join(templatesDir, page),
	}

	tmpl, err := template.New("").Funcs(funcMap).ParseFiles(files...)
	if err != nil {
		http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(status)
	if err = tmpl.ExecuteTemplate(w, "base", data); err != nil {
		http.Error(w, "render error: "+err.Error(), http.StatusInternalServerError)
	}
}

// RenderError renders a simple error page.
func RenderError(w http.ResponseWriter, status int, message string) {
	Render(w, status, "error.html", map[string]any{
		"Status":  status,
		"Message": message,
	})
}
