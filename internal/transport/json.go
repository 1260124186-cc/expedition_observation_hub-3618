package transport

import (
	"context"
	"errors"
	"example.com/expedition-observation-hub/internal/domain"
	"example.com/expedition-observation-hub/internal/input"
	"net/http"
)

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	if errors.Is(err, domain.ErrObservationNotFound) {
		status = http.StatusNotFound
	}
	if errors.Is(err, domain.ErrObservationExists) {
		status = http.StatusConflict
	}
	if errors.Is(err, domain.ErrInvalidTransition) {
		status = http.StatusConflict
	}
	if errors.Is(err, context.Canceled) {
		status = http.StatusRequestTimeout
	}
	_ = input.EncodeJSON(w, status, map[string]string{"error": err.Error()})
}
func writeValue(w http.ResponseWriter, status int, value any) { _ = input.EncodeJSON(w, status, value) }
