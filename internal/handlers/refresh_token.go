package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/Amr-elwetaidy/chirpy/internal/auth"
	"github.com/Amr-elwetaidy/chirpy/internal/types"
)

func (h *Handler) RefreshTokenHandler(w http.ResponseWriter, r *http.Request) {
	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(types.ErrorResponse{Error: "Unauthorized"})
		return
	}

	refreshTokenObject, err := h.Cfg.Db.GetToken(r.Context(), refreshToken)
	if err != nil || refreshTokenObject.ExpiresAt.Before(time.Now()) || refreshTokenObject.RevokedAt.Valid {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(types.ErrorResponse{Error: "Unauthorized"})
		return
	}

	Token, err := auth.MakeJWT(refreshTokenObject.UserID, h.Cfg.TokenSecret, time.Hour)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(types.ErrorResponse{Error: "Something went wrong"})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(types.TokenResponse{
		Token: Token,
	})
}
