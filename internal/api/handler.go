package api

import (
	"errors"
	"io"
	"log"
	"net/http"

	"artifact-cache/internal/cache"
)

type Cache interface {
	Put(key string, data []byte) error
	Get(key string) ([]byte, error)
}

type Handler struct {
	cache Cache
}

func NewHandler(cache Cache) *Handler {
	return &Handler{cache: cache}
}

func (h *Handler) Put(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	data, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	if err := h.cache.Put(key, data); err != nil {
		http.Error(w, "Failed to store artifact", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	data, err := h.cache.Get(key)
	if err != nil {
		if errors.Is(err, cache.ErrCacheMiss) {
			http.Error(w, "Key not found", http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	_, err = w.Write(data)
	if err != nil {
		log.Printf("Response write error in Handler.Get %v", err)
	}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, err := w.Write([]byte("OK"))
	if err != nil {
		log.Printf("Failed to write health response: %v", err)
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("PUT /cache/{key}", h.Put)
	mux.HandleFunc("GET /cache/{key}", h.Get)
	mux.HandleFunc("GET /health", h.Health)
}
