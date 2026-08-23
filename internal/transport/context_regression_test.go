package transport_test

import (
    "context"
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"
    "example.com/expedition-observation-hub/internal/app"
    "example.com/expedition-observation-hub/internal/transport"
)
func TestCanceledIntakeDoesNotPersist(t *testing.T){ r:=transport.NewRouter(app.New()); ctx,cancel:=context.WithCancel(context.Background()); cancel(); req:=httptest.NewRequest("POST","/v1/observations",strings.NewReader(`{"id":"cancel-intake","source":"ridge","summary":"signal trace","latitude":1,"longitude":2}`)).WithContext(ctx); w:=httptest.NewRecorder(); r.ServeHTTP(w,req); if w.Code==http.StatusCreated {t.Fatalf("canceled request was accepted")}; get:=httptest.NewRequest("GET","/v1/observations/cancel-intake",nil); gw:=httptest.NewRecorder(); r.ServeHTTP(gw,get); if gw.Code!=http.StatusNotFound {t.Fatalf("stored canceled observation, status=%d",gw.Code)} }
func TestCanceledClassificationDoesNotAdvance(t *testing.T){ r:=transport.NewRouter(app.New()); req:=httptest.NewRequest("POST","/v1/observations",strings.NewReader(`{"id":"cancel-classify","source":"ridge","summary":"signal trace","latitude":1,"longitude":2}`)); w:=httptest.NewRecorder(); r.ServeHTTP(w,req); ctx,cancel:=context.WithCancel(context.Background()); cancel(); req=httptest.NewRequest("POST","/v1/observations/cancel-classify/classify",strings.NewReader(`{"label":"blue","confidence":0.9}`)).WithContext(ctx); w=httptest.NewRecorder(); r.ServeHTTP(w,req); if w.Code==http.StatusOK {t.Fatalf("canceled classification was accepted")}; req=httptest.NewRequest("POST","/v1/observations/cancel-classify/publish",nil); w=httptest.NewRecorder(); r.ServeHTTP(w,req); if w.Code!=http.StatusConflict {t.Fatalf("canceled classification advanced state, status=%d",w.Code)} }
