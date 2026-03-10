package handlers

import (
	"fmt"
	"net/http"
	"url_shortener/models"
	"url_shortener/storage"
)

type Handler struct {
	store *storage.Store
}

func NewHandler(store *storage.Store) *Handler {
	return &Handler{store: store}
}

func (h *Handler) ShortenURL(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Note Allowed", http.StatusMethodNotAllowed)
		return
	}
	
	r.ParseForm()
	longURL := r.FormValue("url")
	if longURL == "" {
		http.Error(w, "missing 'url' parameter", http.StatusBadRequest)
		return
	}
	
	if !models.IsValidURL(longURL) {
		http.Error(w, "invalid URL, must start with http:// or https://", http.StatusBadRequest)
		return
	}
	
	shortCode := r.FormValue("alias")
	if shortCode == "" {
		shortCode = models.GenerateShortURL()
	} else if h.store.Exists(shortCode) {
		http.Error(w, "alias already taken", http.StatusConflict)
		return
	}
	
	if err := h.store.Save(shortCode, longURL); err != nil {
		http.Error(w, "failed to save URL", http.StatusInternalServerError)
		return
	}
	
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("http://localhost:8080/" + shortCode))
}

func (h *Handler) RedirectURL(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	shortURL := r.URL.Path[1:]
	fmt.Println("shortURL:", shortURL)
	
	longURL, exists := h.store.Get(shortURL)
	
	if !exists {
		w.WriteHeader(http.StatusNotFound)
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(`
			<!DOCTYPE html>
        <html>
        <head><title>404 - Not Found</title></head>
        <body style="font-family: sans-serif; text-align: center; padding: 50px;">
            <h1>404</h1>
            <p>Short URL <b>/` + shortURL + `</b> tidak ditemukan.</p>
            <a href="/">Kembali</a>
        </body>
        </html>
        `))
		return
	}
	
	http.Redirect(w,r,longURL, http.StatusFound)
}



