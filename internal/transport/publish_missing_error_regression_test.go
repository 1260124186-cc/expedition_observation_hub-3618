package transport_test

import (
  "example.com/expedition-observation-hub/internal/app"
  "example.com/expedition-observation-hub/internal/transport"
  "net/http"
  "net/http/httptest"
  "strings"
  "testing"
)

func TestPublishingRemovedObservationKeepsNotFoundStatus(t *testing.T) {
 r:=transport.NewRouter(app.New()); req:=httptest.NewRequest(http.MethodPost,"/v1/observations/retired-publication/publish",nil); w:=httptest.NewRecorder(); r.ServeHTTP(w,req)
 if w.Code!=http.StatusNotFound { t.Fatalf("expected 404 for retired publication, got %d: %s",w.Code,w.Body.String()) }
}

func TestPublishingExistingObservationStillSucceeds(t *testing.T) { r:=transport.NewRouter(app.New()); c:=httptest.NewRequest(http.MethodPost,"/v1/observations",strings.NewReader(`{"id":"live-publication","source":"ridge","summary":"signal","latitude":1,"longitude":2}`)); cw:=httptest.NewRecorder(); r.ServeHTTP(cw,c); cl:=httptest.NewRequest(http.MethodPost,"/v1/observations/live-publication/classify",strings.NewReader(`{"label":"amber","confidence":0.8}`)); clw:=httptest.NewRecorder(); r.ServeHTTP(clw,cl); req:=httptest.NewRequest(http.MethodPost,"/v1/observations/live-publication/publish",nil); w:=httptest.NewRecorder(); r.ServeHTTP(w,req); if w.Code!=http.StatusOK {t.Fatalf("expected 200, got %d",w.Code)} }
