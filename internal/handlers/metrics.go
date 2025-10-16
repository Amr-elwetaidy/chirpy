package handlers

import (
	"fmt"
	"net/http"
	"text/template"
)

func (h *Handler) MiddlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.Cfg.FileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (h *Handler) MetricsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	tmpl, err := template.ParseFiles("metrics.html")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(fmt.Appendf([]byte{}, "Error: %v", err))
		return
	}
	tmpl.Execute(w, map[string]int{
		"Hits": int(h.Cfg.FileserverHits.Load()),
	})
}
