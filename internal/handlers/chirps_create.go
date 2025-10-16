package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/Amr-elwetaidy/chirpy/internal/database"
	"github.com/Amr-elwetaidy/chirpy/internal/middleware"
	"github.com/Amr-elwetaidy/chirpy/internal/types"
	"github.com/google/uuid"
)

func (h *Handler) CreateChirpHandler(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body string `json:"body"`
	}

	w.Header().Set("Content-Type", "application/json")

	userID, ok := middleware.GetUserID(r.Context())
	if !ok || userID == uuid.Nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(types.ErrorResponse{Error: "Unauthorized"})
		return
	}

	params := parameters{}
	err := json.NewDecoder(r.Body).Decode(&params)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(types.ErrorResponse{Error: "Invalid request body"})
		return
	}

	if len(params.Body) > 140 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(types.ErrorResponse{Error: "Chirp is too long"})
		return
	}

	chirp, err := h.Cfg.Db.CreateChirp(r.Context(), database.CreateChirpParams{
		Body:   cleanProfanity(params.Body),
		UserID: userID,
	})
	if err != nil {
		fmt.Println("Error creating chirp:", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(types.ErrorResponse{Error: "Something went wrong"})
		return
	}

	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(types.Chirp{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID,
	})
}

func cleanProfanity(text string) string {
	badWords := []string{"kerfuffle", "sharbert", "fornax"}

	words := strings.Split(text, " ")
	for i, word := range words {
		lowerWord := strings.ToLower(word)
		for _, badWord := range badWords {
			if lowerWord == badWord {
				word = "****"
			}
		}
		words[i] = word
	}

	return strings.Join(words, " ")
}
