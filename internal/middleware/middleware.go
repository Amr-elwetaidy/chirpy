package middleware

import "github.com/Amr-elwetaidy/chirpy/internal/types"

type Middleware struct {
	Cfg *types.ApiConfig
}

func NewMiddleware(cfg *types.ApiConfig) *Middleware {
	return &Middleware{Cfg: cfg}
}
