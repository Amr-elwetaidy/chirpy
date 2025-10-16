package handlers

import "github.com/Amr-elwetaidy/chirpy/internal/types"

type Handler struct {
	Cfg *types.ApiConfig
}

func NewHandler(cfg *types.ApiConfig) *Handler {
	return &Handler{Cfg: cfg}
}
