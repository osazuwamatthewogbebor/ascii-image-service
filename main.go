package main

import (
	"log"
	"net/http"
)

func main() {

	mux := http.NewServeMux()

	// Old way of adding 404 route, before GO 1.22
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			notFoundHandler(w, r)
			return
		}
		indexHandler(w, r)
	})

	// Newer way of adding 404 route. GO 1.22+
	// mux.HandleFunc("GET /{$}", indexHandler)
	// mux.HandleFunc("GET /", notFoundHandler)

	mux.HandleFunc("POST /upload", uploadHandler)

	fs := http.FileServer(http.Dir("static"))
	mux.Handle("GET /static/", http.StripPrefix("/static/", fs))

	log.Println("Server running on :4000")
	err := http.ListenAndServe(":4000", mux)
	if err != nil {
		log.Fatal(err)
	}
}
