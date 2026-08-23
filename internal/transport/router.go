package transport

import (
	"net/http"
)

func NewRouter(a Backend) http.Handler {
	h := &Handler{App: a}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", h.health)
	mux.HandleFunc("GET /v1/observations", h.listObservations)
	mux.HandleFunc("POST /v1/observations", h.create)
	mux.HandleFunc("GET /v1/observations/{id}", h.observation)
	mux.HandleFunc("POST /v1/observations/{id}/classify", h.observation)
	mux.HandleFunc("POST /v1/observations/{id}/publish", h.observation)
	mux.HandleFunc("GET /v1/catalog", h.catalog)
	return mux
}
