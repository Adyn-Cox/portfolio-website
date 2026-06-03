package handlers

import (
	"html/template"
	"net/http"
)

func FantasyHandler(w http.ResponseWriter, r*http.Request){
	tmpl := template.Must(template.ParseFiles(
		"templates/pages/fantasy.html",
		"templates/components/nav.html",
	))
	tmpl.ExecuteTemplate(w, "fantasy.html", nil)
}
