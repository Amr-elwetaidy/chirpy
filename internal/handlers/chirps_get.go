package handlers

import (
	"encoding/json"
	"net/http"
	"sort"

	"github.com/Amr-elwetaidy/chirpy/internal/database"
	"github.com/Amr-elwetaidy/chirpy/internal/types"
	"github.com/google/uuid"
)

func (h *Handler) GetChirpsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var dbChirps []database.Chirp
	var err error

	// Check if author_id query parameter is provided
	authorIDStr := r.URL.Query().Get("author_id")
	if authorIDStr != "" {
		authorID, parseErr := uuid.Parse(authorIDStr)
		if parseErr != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(types.ErrorResponse{Error: "Invalid author_id"})
			return
		}
		dbChirps, err = h.Cfg.Db.GetChirpsByAuthor(r.Context(), authorID)
	} else {
		dbChirps, err = h.Cfg.Db.GetChirps(r.Context())
	}

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(types.ErrorResponse{Error: "Something went wrong"})
		return
	}

	chirps := []types.Chirp{}
	for _, dbChirp := range dbChirps {
		chirps = append(chirps, types.Chirp{
			ID:        dbChirp.ID,
			CreatedAt: dbChirp.CreatedAt,
			UpdatedAt: dbChirp.UpdatedAt,
			Body:      dbChirp.Body,
			UserID:    dbChirp.UserID,
		})
	}

	sortOrder := r.URL.Query().Get("sort")
	if sortOrder == "desc" {
		sort.Slice(chirps, func(i, j int) bool {
			return chirps[i].CreatedAt.After(chirps[j].CreatedAt)
		})
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(chirps)
}

func (h *Handler) GetChirpHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	s := r.PathValue("id")
	id, err := uuid.Parse(s)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(types.ErrorResponse{Error: "Invalid chirp ID"})
		return
	}

	chirp, err := h.Cfg.Db.GetChirp(r.Context(), id)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(types.ErrorResponse{Error: "Chirp not found"})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(types.Chirp{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID,
	})
}
