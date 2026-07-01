package main

import (
	"html/template"
	"net/http"
	"fmt"
)

type PageData struct {
	Result string
}

func asciiArtHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	text := r.FormValue("text")
	bannerType := r.FormValue("banner")

	var bannerFile string

	switch bannerType {
	case "standard":
		bannerFile = "banners/standard.txt"
	case "shadow":
		bannerFile = "banners/shadow.txt"
	case "thinkertoy":
		bannerFile = "banners/thinkertoy.txt"
	default:
		http.Error(w, "Invalid banner", http.StatusBadRequest)
		return
	}

	fmt.Println("Loading:", bannerFile)
	banner, err := loadBanner(bannerFile)
	if err != nil {
		http.Error(w, "Banner not found", http.StatusNotFound)
		return
	}

	result := generateArt(text, banner)

	tmpl, err := template.ParseFiles("templates/template.html")
	if err != nil {
		http.Error(w, "Template not found", http.StatusNotFound)
		return
	}

	data := PageData{
		Result: result,
	}

	tmpl.Execute(w, data)
}
