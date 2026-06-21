package main

import (
	"log"
	"net/http"

	"urlwatch/internal/api"
	"urlwatch/internal/checker"
	"urlwatch/internal/store"
)

func main() {
	store := store.NewMemoryStore()
	checker := checker.NewHTTPChecker()
	handler := api.NewHandler(store, checker)

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/checks", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			handler.CreateCheck(w, r)
			return
		}
		http.NotFound(w, r)
	})
	mux.HandleFunc("/healthz", handler.Health)
	mux.HandleFunc("/v1/checks/", handler.GetCheck)

	log.Println("starting server on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
