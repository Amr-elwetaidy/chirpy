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

	dbChirps, err := h.Cfg.Db.GetChirps(r.Context())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(types.ErrorResponse{Error: "Something went wrong"})
		return
	}

	authorIDStr := r.URL.Query().Get("author_id")
	if authorIDStr != "" {
		authorID, err := uuid.Parse(authorIDStr)
		if err != nil {
			var filteredDBChirps []database.Chirp
			for _, chirp := range dbChirps {
				if chirp.UserID == authorID {
					filteredDBChirps = append(filteredDBChirps, chirp)
				}
			}
			dbChirps = filteredDBChirps
		}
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
			return chirps[i].ID.String() > chirps[j].ID.String()
		})
	} else {
		sort.Slice(chirps, func(i, j int) bool {
			return chirps[i].ID.String() < chirps[j].ID.String()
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
