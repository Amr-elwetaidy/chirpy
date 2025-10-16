package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/Amr-elwetaidy/chirpy/internal/auth"
	"github.com/Amr-elwetaidy/chirpy/internal/database"
	"github.com/Amr-elwetaidy/chirpy/internal/types"
)

func (h *Handler) RevokeTokenHandler(w http.ResponseWriter, r *http.Request) {
	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(types.ErrorResponse{Error: "Unauthorized"})
		return
	}

	err = h.Cfg.Db.RevokeToken(r.Context(), database.RevokeTokenParams{Token: refreshToken, RevokedAt: sql.NullTime{Time: time.Now(), Valid: true}})
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(types.ErrorResponse{Error: "Unauthorized"})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
