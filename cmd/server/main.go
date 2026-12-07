package main

import (
	"log"
	"net/http"
	"os"

	"artifact-cache/internal/api"
	"artifact-cache/internal/cache"
	"artifact-cache/internal/cas"
)

func main() {
	dataDir := os.Getenv("DATA_DIR")
	if dataDir == "" {
		dataDir = "./data"
	}
	store, err := cas.NewStore(dataDir)
	if err != nil {
		log.Fatalf("Store creation failed, %v", err)
	}
	c, err := cache.NewCache(store)
	if err != nil {
		log.Fatalf("Cache creation failed, %v", err)
	}
	handler := api.NewHandler(c)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	log.Fatal(http.ListenAndServe(":8080", mux))
}
