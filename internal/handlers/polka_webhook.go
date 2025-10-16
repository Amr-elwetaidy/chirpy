package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/Amr-elwetaidy/chirpy/internal/auth"
	"github.com/google/uuid"
)

func (h *Handler) PolkaWebhookHandler(w http.ResponseWriter, r *http.Request) {
	type webhookData struct {
		UserID uuid.UUID `json:"user_id"`
	}

	type webhookRequest struct {
		Event string      `json:"event"`
		Data  webhookData `json:"data"`
	}

	apiKey, err := auth.GetAPIKey(r.Header)
	if err != nil || apiKey != h.Cfg.PolkaKey {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	var params webhookRequest
	err = json.NewDecoder(r.Body).Decode(&params)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if params.Event != "user.upgraded" {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	_, err = h.Cfg.Db.UpgradeUserToChirpyRed(r.Context(), params.Data.UserID)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
