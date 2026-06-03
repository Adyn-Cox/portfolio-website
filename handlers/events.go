package handlers

import (
	"html/template"
	"net/http"
)

func EventsHandler(w http.ResponseWriter, r*http.Request){
	tmpl := template.Must(template.ParseFiles(
		"templates/pages/events.html",
		"templates/components/nav.html",
	))
	tmpl.ExecuteTemplate(w, "events.html", nil)

}
