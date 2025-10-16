package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/Amr-elwetaidy/chirpy/internal/middleware"
	"github.com/Amr-elwetaidy/chirpy/internal/types"
	"github.com/google/uuid"
)

func (h *Handler) DeleteChirpHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	s := r.PathValue("id")
	chirpID, err := uuid.Parse(s)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(types.ErrorResponse{Error: "Invalid chirp ID"})
		return
	}

	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(types.ErrorResponse{Error: "Unauthorized"})
		return
	}

	chirp, err := h.Cfg.Db.GetChirp(r.Context(), chirpID)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(types.ErrorResponse{Error: "Chirp not found"})
		return
	}

	if chirp.UserID != userID {
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(types.ErrorResponse{Error: "Forbidden"})
		return
	}

	err = h.Cfg.Db.DeleteChirp(r.Context(), chirpID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(types.ErrorResponse{Error: "Something went wrong"})
		return
	}

	w.Header().Del("Content-Type")
	w.WriteHeader(http.StatusNoContent)
}
