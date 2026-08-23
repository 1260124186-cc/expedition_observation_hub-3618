package input

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func DecodeJSON[T any](r *http.Request, out *T) error {
	if r.Body == nil {
		return fmt.Errorf("request body is missing")
	}
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(out); err != nil {
		return fmt.Errorf("decode request: %w", err)
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return fmt.Errorf("request contains trailing data")
	}
	return nil
}
func EncodeJSON(w http.ResponseWriter, status int, value any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(value)
}
