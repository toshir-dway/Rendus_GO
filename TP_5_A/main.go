package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

type Item struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

var items = []Item{
	{ID: "1", Name: "Produit A", Description: "Description du produit A"},
	{ID: "2", Name: "Produit B", Description: "Description du produit B"},
}

func findItemByID(id string) (*Item, int, bool) {
	for i, item := range items {
		if item.ID == id {
			return &item, i, true
		}
	}
	return nil, -1, false
}

func getItemsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(items); err != nil {
		http.Error(w, "Erreur de sérialisation JSON", http.StatusInternalServerError)
		return
	}
}
func getItemHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/items/"), "/")
	if len(parts) != 1 || parts[0] == "" {
		http.Error(w, "ID manquant ou invalide", http.StatusBadRequest)
		return
	}
	id := parts[0]

	item, _, found := findItemByID(id)
	if !found {
		http.Error(w, "Item non trouvé", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(item); err != nil {
		http.Error(w, "Erreur de sérialisation JSON", http.StatusInternalServerError)
		return
	}
}

func createItemHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}
	var newItem Item
	if err := json.NewDecoder(r.Body).Decode(&newItem); err != nil {
		http.Error(w, "Corps de requête JSON invalide", http.StatusBadRequest)
		return
	}
	newItem.ID = uuid.New().String()
	items = append(items, newItem)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(newItem); err != nil {
		http.Error(w, "Erreur de sérialisation JSON", http.StatusInternalServerError)
		return
	}
}

func updateItemHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/items/"), "/")
	if len(parts) != 1 || parts[0] == "" {
		http.Error(w, "ID manquant ou invalide", http.StatusBadRequest)
		return
	}
	id := parts[0]

	var updatedItem Item
	if err := json.NewDecoder(r.Body).Decode(&updatedItem); err != nil {
		http.Error(w, "Corps de requête JSON invalide", http.StatusBadRequest)
		return
	}

	_, index, found := findItemByID(id)
	if !found {
		http.Error(w, "Item non trouvé", http.StatusNotFound)
		return
	}
	updatedItem.ID = id
	items[index] = updatedItem

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(updatedItem); err != nil {
		http.Error(w, "Erreur de sérialisation JSON", http.StatusInternalServerError)
		return
	}
}

func deleteItemHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/items/"), "/")
	if len(parts) != 1 || parts[0] == "" {
		http.Error(w, "ID manquant ou invalide", http.StatusBadRequest)
		return
	}
	id := parts[0]

	_, index, found := findItemByID(id)
	if !found {
		http.Error(w, "Item non trouvé", http.StatusNotFound)
		return
	}
	items = append(items[:index], items[index+1:]...)
	w.WriteHeader(http.StatusNoContent)
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/items", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			getItemsHandler(w, r)
		case http.MethodPost:
			createItemHandler(w, r)
		default:
			http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/items/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			getItemHandler(w, r)
		case http.MethodPut:
			updateItemHandler(w, r)
		case http.MethodDelete:
			deleteItemHandler(w, r)
		default:
			http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		}
	})

	log.Println("Serveur démarré sur :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("Erreur de démarrage du serveur: %v", err)
	}
}
