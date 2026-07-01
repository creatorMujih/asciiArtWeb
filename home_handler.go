package main

import (
	"html/template"
	"net/http"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Error(w, "404 page not found", http.StatusNotFound)
		return
	}

	tmpl, err := template.ParseFiles("templates/template.html")
	if err != nil {
		http.Error(w, "Template not found", http.StatusNotFound)
		return
	}

	tmpl.Execute(w, nil)
}
