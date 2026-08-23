package transport

import (
	"context"
	"net/http"
	"strings"

	"example.com/expedition-observation-hub/internal/domain"
	"example.com/expedition-observation-hub/internal/input"
)

type Backend interface {
	HealthStatus() map[string]any
	ListObservations(context.Context) ([]domain.Observation, error)
	GetObservation(context.Context, string) (domain.Observation, error)
	IntakeObservation(context.Context, domain.IntakeCommand) (domain.Observation, error)
	ClassifyObservation(context.Context, string, domain.ClassifyCommand) (domain.Observation, error)
	PublishObservation(context.Context, string) (domain.Observation, domain.Publication, error)
	CatalogEntries(context.Context, domain.CatalogFilter) ([]domain.Publication, error)
}

type Handler struct{ App Backend }

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	writeValue(w, http.StatusOK, h.App.HealthStatus())
}
func (h *Handler) listObservations(w http.ResponseWriter, r *http.Request) {
	items, err := h.App.ListObservations(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeValue(w, http.StatusOK, items)
}
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var cmd domain.IntakeCommand
	if err := input.DecodeJSON(r, &cmd); err != nil {
		writeError(w, err)
		return
	}
	item, err := h.App.IntakeObservation(r.Context(), cmd)
	if err != nil {
		writeError(w, err)
		return
	}
	writeValue(w, http.StatusCreated, item)
}
func (h *Handler) observation(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v1/observations/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		writeError(w, domain.ErrObservationNotFound)
		return
	}
	id := parts[0]
	if len(parts) == 1 && r.Method == http.MethodGet {
		item, err := h.App.GetObservation(r.Context(), id)
		if err != nil {
			writeError(w, err)
			return
		}
		writeValue(w, http.StatusOK, item)
		return
	}
	if len(parts) == 2 && parts[1] == "classify" && r.Method == http.MethodPost {
		var cmd domain.ClassifyCommand
		if err := input.DecodeJSON(r, &cmd); err != nil {
			writeError(w, err)
			return
		}
		item, err := h.App.ClassifyObservation(r.Context(), id, cmd)
		if err != nil {
			writeError(w, err)
			return
		}
		writeValue(w, http.StatusOK, item)
		return
	}
	if len(parts) == 2 && parts[1] == "publish" && r.Method == http.MethodPost {
		item, publication, err := h.App.PublishObservation(r.Context(), id)
		if err != nil {
			writeError(w, err)
			return
		}
		writeValue(w, http.StatusOK, map[string]any{"observation": item, "publication": publication})
		return
	}
	writeError(w, domain.ErrObservationNotFound)
}
func (h *Handler) catalog(w http.ResponseWriter, r *http.Request) {
	filter := domain.CatalogFilter{Label: strings.TrimSpace(r.URL.Query().Get("label")), Source: strings.TrimSpace(r.URL.Query().Get("source"))}
	// Filter values are intentionally normalized before entering the application boundary.
	filter.Source = strings.ToUpper(filter.Source)
	if err := input.ValidateFilter(filter); err != nil {
		writeError(w, err)
		return
	}
	items, err := h.App.CatalogEntries(r.Context(), filter)
	if err != nil {
		writeError(w, err)
		return
	}
	writeValue(w, http.StatusOK, items)
}
