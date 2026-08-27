package transport_test

import (
  "example.com/expedition-observation-hub/internal/app"
  "example.com/expedition-observation-hub/internal/transport"
  "net/http"
  "net/http/httptest"
  "strings"
  "testing"
)

func TestDuplicateIntakeKeepsConflictStatus(t *testing.T) {
  r:=transport.NewRouter(app.New())
  body:=`{"id":"duplicate-ridge","source":"ridge","summary":"signal","latitude":1,"longitude":2}`
  first:=httptest.NewRequest(http.MethodPost,"/v1/observations",strings.NewReader(body)); firstW:=httptest.NewRecorder(); r.ServeHTTP(firstW,first)
  if firstW.Code!=http.StatusCreated { t.Fatalf("expected first intake 201, got %d",firstW.Code) }
  retry:=httptest.NewRequest(http.MethodPost,"/v1/observations",strings.NewReader(body)); retryW:=httptest.NewRecorder(); r.ServeHTTP(retryW,retry)
  if retryW.Code!=http.StatusConflict { t.Fatalf("expected duplicate intake 409, got %d: %s",retryW.Code,retryW.Body.String()) }
}

func TestFirstIntakeStillSucceeds(t *testing.T) {
  r:=transport.NewRouter(app.New())
  req:=httptest.NewRequest(http.MethodPost,"/v1/observations",strings.NewReader(`{"id":"fresh-ridge","source":"ridge","summary":"signal","latitude":1,"longitude":2}`)); w:=httptest.NewRecorder(); r.ServeHTTP(w,req)
  if w.Code!=http.StatusCreated { t.Fatalf("expected 201, got %d",w.Code) }
}
