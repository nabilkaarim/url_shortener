package main

import (
	"net/http"
	"url_shortener/handlers"
	"url_shortener/storage"
)

func main() {
	store, err := storage.NewStore()
	
	if err != nil {
		println("failed to init storage: ", err.Error())
	}
	
	handler := handlers.NewHandler(store)
	
	http.HandleFunc("/shorten", handler.ShortenURL)
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
    if r.URL.Path == "/" {
        http.ServeFile(w, r, "./static/index.html")
        return
    }
    handler.RedirectURL(w, r)
	})
	
	port := ":8080"
	println("Server is running on port : ", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		println("Error starting server : ", err)
	}
	
}