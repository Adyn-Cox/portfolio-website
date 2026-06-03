package main

import (
	"net/http"
	"github.com/Adyn-Cox/portfolio/handlers"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main(){
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	r.Get("/", handlers.HomeHandler)
	r.Get("/about", handlers.AboutHandler)
	r.Get("/projects", handlers.ProjectsHandler)
	r.Get("/events", handlers.EventsHandler)
	r.Get("/fantasy", handlers.FantasyHandler)

	http.ListenAndServe(":8080", r)
}
