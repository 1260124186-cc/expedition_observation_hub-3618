package transport_test

import (
	"example.com/expedition-observation-hub/internal/app"
	"example.com/expedition-observation-hub/internal/transport"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHTTPIntake(t *testing.T) {
	r := transport.NewRouter(app.New())
	req := httptest.NewRequest("POST", "/v1/observations", strings.NewReader(`{"id":"t","source":"lab","summary":"s","latitude":0,"longitude":0}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != 201 || !strings.Contains(w.Body.String(), "pending_classification") {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
}
