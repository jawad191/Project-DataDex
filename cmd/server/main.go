package main

import (
	"log"
	"net/http"

	"project-datadex/internal/handlers"
	"project-datadex/internal/store"
)

var h *handlers.Handler

func homePage(w http.ResponseWriter, r *http.Request) {
	h.Home(w, r)
}

func detailPage(w http.ResponseWriter, r *http.Request) {
	h.MangaDetail(w, r)
}

func toggleFav(w http.ResponseWriter, r *http.Request) {
	h.ToggleFavorite(w, r)
}

func coverPage(w http.ResponseWriter, r *http.Request) {
	h.Cover(w, r)
}

func main() {
	st := store.New()

	favs, err := store.NewFavorites("data/favorites.json")
	if err != nil {
		log.Fatal(err)
	}

	var tmplErr error
	h, tmplErr = handlers.New(st, favs, "templates")
	if tmplErr != nil {
		log.Fatal(tmplErr)
	}

	http.HandleFunc("GET /", homePage)
	http.HandleFunc("GET /manga/{id}", detailPage)
	http.HandleFunc("POST /favorites/toggle", toggleFav)
	http.HandleFunc("GET /covers/{id}/{file}", coverPage)

	fs := http.FileServer(http.Dir("static"))
	http.Handle("GET /static/", http.StripPrefix("/static/", fs))

	log.Println("Serveur sur http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
