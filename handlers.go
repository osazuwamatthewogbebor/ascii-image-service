package main

import (
	"ascii-web-image/ascii"
	"html/template"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
)

var tmpl = template.Must(template.ParseFiles("templates/index.html"))
var notFoundTmpl = template.Must(template.ParseFiles("templates/404.html"))

func notFoundHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	notFoundTmpl.Execute(w, nil)
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	tmpl.Execute(w, nil)
}

func uploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	file, _, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "Invalid file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		http.Error(w, "Unsupported image", http.StatusBadRequest)
		return
	}

	asciiArt := ascii.Convert(img, 150)

	tmpl.Execute(w, map[string]string{
		"ASCII": asciiArt,
	})
}
