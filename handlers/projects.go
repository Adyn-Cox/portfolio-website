package handlers

import (
	"html/template"
	"net/http"
)

func ProjectsHandler(w http.ResponseWriter, r*http.Request){
	tmpl := template.Must(template.ParseFiles(
		"templates/pages/projects.html",
		"templates/components/nav.html",
	))
	tmpl.ExecuteTemplate(w, "projects.html", nil)

}
