package conf

import (
	"bytes"
	"embed"
	"text/template"
)

var templates *template.Template

func InitTemplates(fs embed.FS) {
	templates = template.Must(template.ParseFS(fs, "templates/*.tmpl"))
}

func Generate(conf *NginxConf) ([]byte, error) {
	var buf bytes.Buffer
	if err := templates.ExecuteTemplate(&buf, "conf.tmpl", conf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
