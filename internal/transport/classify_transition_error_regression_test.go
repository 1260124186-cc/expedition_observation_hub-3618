package transport_test

import (
  "example.com/expedition-observation-hub/internal/app"
  "example.com/expedition-observation-hub/internal/transport"
  "net/http"
  "net/http/httptest"
  "strings"
  "testing"
)

func TestReclassifyingPublishedObservationKeepsConflictStatus(t *testing.T) {
 r:=transport.NewRouter(app.New()); create:=httptest.NewRequest(http.MethodPost,"/v1/observations",strings.NewReader(`{"id":"published-reclassify","source":"ridge","summary":"signal","latitude":1,"longitude":2}`)); cw:=httptest.NewRecorder(); r.ServeHTTP(cw,create); if cw.Code!=http.StatusCreated {t.Fatal(cw.Code)}
 class:=httptest.NewRequest(http.MethodPost,"/v1/observations/published-reclassify/classify",strings.NewReader(`{"label":"amber","confidence":0.8}`)); xw:=httptest.NewRecorder(); r.ServeHTTP(xw,class); if xw.Code!=http.StatusOK {t.Fatalf("classify %d",xw.Code)}
 pub:=httptest.NewRequest(http.MethodPost,"/v1/observations/published-reclassify/publish",nil); pw:=httptest.NewRecorder(); r.ServeHTTP(pw,pub); if pw.Code!=http.StatusOK {t.Fatalf("publish %d",pw.Code)}
 req:=httptest.NewRequest(http.MethodPost,"/v1/observations/published-reclassify/classify",strings.NewReader(`{"label":"blue","confidence":0.9}`)); w:=httptest.NewRecorder(); r.ServeHTTP(w,req)
 if w.Code!=http.StatusConflict { t.Fatalf("expected 409 for reclassifying published observation, got %d: %s",w.Code,w.Body.String()) }
}

func TestClassifyingPendingObservationStillSucceeds(t *testing.T) { r:=transport.NewRouter(app.New()); c:=httptest.NewRequest(http.MethodPost,"/v1/observations",strings.NewReader(`{"id":"pending-classification","source":"ridge","summary":"signal","latitude":1,"longitude":2}`)); cw:=httptest.NewRecorder(); r.ServeHTTP(cw,c); req:=httptest.NewRequest(http.MethodPost,"/v1/observations/pending-classification/classify",strings.NewReader(`{"label":"amber","confidence":0.8}`)); w:=httptest.NewRecorder(); r.ServeHTTP(w,req); if w.Code!=http.StatusOK {t.Fatalf("expected 200, got %d",w.Code)} }
