package transport_test

import (
  "example.com/expedition-observation-hub/internal/app"
  "example.com/expedition-observation-hub/internal/transport"
  "net/http"
  "net/http/httptest"
  "strings"
  "testing"
)

func TestMissingObservationKeepsNotFoundStatus(t *testing.T) {
 r:=transport.NewRouter(app.New()); req:=httptest.NewRequest(http.MethodGet,"/v1/observations/retired-detail",nil); w:=httptest.NewRecorder(); r.ServeHTTP(w,req)
 if w.Code!=http.StatusNotFound { t.Fatalf("expected 404 for retired detail, got %d: %s",w.Code,w.Body.String()) }
}

func TestExistingObservationDetailStillSucceeds(t *testing.T) { r:=transport.NewRouter(app.New()); c:=httptest.NewRequest(http.MethodPost,"/v1/observations",strings.NewReader(`{"id":"live-detail","source":"ridge","summary":"signal","latitude":1,"longitude":2}`)); cw:=httptest.NewRecorder(); r.ServeHTTP(cw,c); req:=httptest.NewRequest(http.MethodGet,"/v1/observations/live-detail",nil); w:=httptest.NewRecorder(); r.ServeHTTP(w,req); if w.Code!=http.StatusOK {t.Fatalf("expected 200, got %d",w.Code)} }
