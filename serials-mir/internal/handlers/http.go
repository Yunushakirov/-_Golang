package handlers

import (
	"encoding/json"
	"net/http"
	"serials-mir/internal/repository"
)

type Handler struct {
	Repo *repository.Storage
}

func enableCORS(w *http.ResponseWriter) {
	(*w).Header().Set("Access-Control-Allow-Origin", "*")
	(*w).Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	(*w).Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

func (h *Handler) GetContentHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(&w)
	if r.Method == "OPTIONS" {
		return
	}

	category := r.URL.Query().Get("category")
	search := r.URL.Query().Get("search")

	data := h.Repo.GetContent(category, search)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}
