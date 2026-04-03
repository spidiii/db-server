package templates

import (
	"embed"
	"html/template"
	"net/url"
)

//go:embed *.html
var fs embed.FS

var (
	Summary *template.Template
	ByName  *template.Template
	Form *template.Template
	Rules *template.Template
)


func init() {
	var err error

	funcMap := template.FuncMap{
        "pathEscape": url.PathEscape,   // ← из "net/url"
    }

    t := template.New("").Funcs(funcMap)
	Summary, err = t.ParseFS(fs, "summary.html")
	if err != nil {
		panic("failed to parse template: " + err.Error())
	}

	Rules, err = t.ParseFS(fs, "rules.html")
	if err != nil {
		panic("failed to parse template: " + err.Error())
	}

	ByName, err = t.ParseFS(fs, "byName.html")
	if err != nil {
		panic(err)
	}

	Form, err = t.ParseFS(fs, "form.html")
	if err != nil {
		panic(err)
	}
}