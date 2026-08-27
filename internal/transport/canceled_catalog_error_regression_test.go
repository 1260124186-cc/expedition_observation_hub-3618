package transport_test

import (
  "context"
  "example.com/expedition-observation-hub/internal/app"
  "example.com/expedition-observation-hub/internal/transport"
  "net/http"
  "net/http/httptest"
  "testing"
)

func TestCanceledCatalogRequestKeepsTimeoutStatus(t *testing.T) {
  r:=transport.NewRouter(app.New())
  ctx,cancel:=context.WithCancel(context.Background()); cancel()
  req:=httptest.NewRequest(http.MethodGet,"/v1/catalog",nil).WithContext(ctx); w:=httptest.NewRecorder(); r.ServeHTTP(w,req)
  if w.Code!=http.StatusRequestTimeout { t.Fatalf("expected canceled catalog request 408, got %d: %s",w.Code,w.Body.String()) }
}

func TestActiveCatalogRequestStillSucceeds(t *testing.T) {
  r:=transport.NewRouter(app.New()); req:=httptest.NewRequest(http.MethodGet,"/v1/catalog",nil); w:=httptest.NewRecorder(); r.ServeHTTP(w,req)
  if w.Code!=http.StatusOK { t.Fatalf("expected 200, got %d",w.Code) }
}
