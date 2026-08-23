package transport_test

import (
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"
    "example.com/expedition-observation-hub/internal/app"
    "example.com/expedition-observation-hub/internal/transport"
)
func safeServe(r http.Handler, req *http.Request) (code int, panicked bool) { defer func(){ if recover()!=nil { panicked=true } }(); w:=httptest.NewRecorder(); r.ServeHTTP(w,req); return w.Code,false }
func TestIntakeReviewInputDoesNotPanic(t *testing.T){ req:=httptest.NewRequest("POST","/v1/observations",strings.NewReader(`{"id":"panic-intake","source":"ridge","summary":"fault signal trace","latitude":1,"longitude":2}`)); code,panicked:=safeServe(transport.NewRouter(app.New()),req); if panicked || code!=http.StatusCreated {t.Fatalf("code=%d panicked=%v",code,panicked)} }
func TestVioletPublicationDoesNotPanic(t *testing.T){ r:=transport.NewRouter(app.New()); for _,x:=range []struct{method,path,body string}{{"POST","/v1/observations",`{"id":"panic-publish","source":"ridge","summary":"signal trace","latitude":1,"longitude":2}`},{"POST","/v1/observations/panic-publish/classify",`{"label":"violet","confidence":0.9}`},{"POST","/v1/observations/panic-publish/publish",""}} { req:=httptest.NewRequest(x.method,x.path,strings.NewReader(x.body)); code,panicked:=safeServe(r,req); if panicked || code>=500 {t.Fatalf("%s code=%d panicked=%v",x.path,code,panicked)} } }
