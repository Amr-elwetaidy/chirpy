package handlers

import (
	"net/http"
)

func (h *Handler) ResetHandler(w http.ResponseWriter, r *http.Request) {
	if h.Cfg.Status != "dev" {
		w.WriteHeader(http.StatusForbidden)
		return
	}

	h.Cfg.FileserverHits.Store(0)
	h.Cfg.Db.ClearUsers(r.Context())

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}
