package transport_test

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
    "example.com/expedition-observation-hub/internal/app"
)
func TestCatalogSourceFilterCaseInsensitive(t *testing.T) {
    h := app.New().Handler()
    post := func(path, body string) *httptest.ResponseRecorder {
        r := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body)); r.Header.Set("Content-Type", "application/json")
        w := httptest.NewRecorder(); h.ServeHTTP(w,r); return w
    }
    if w:=post("/v1/observations", `{"id":"src-case-1","source":"north-ridge","summary":"clear stable signal","latitude":12,"longitude":44}`); w.Code!=http.StatusCreated { t.Fatalf("intake=%d %s",w.Code,w.Body.String()) }
    if w:=post("/v1/observations/src-case-1/classify", `{"label":"green","confidence":0.9}`); w.Code!=http.StatusOK { t.Fatalf("classify=%d %s",w.Code,w.Body.String()) }
    if w:=post("/v1/observations/src-case-1/publish", ``); w.Code!=http.StatusOK { t.Fatalf("publish=%d %s",w.Code,w.Body.String()) }
    req:=httptest.NewRequest(http.MethodGet,"/v1/catalog?source=NORTH-RIDGE",nil); w:=httptest.NewRecorder(); h.ServeHTTP(w,req)
    if w.Code!=http.StatusOK { t.Fatalf("catalog=%d %s",w.Code,w.Body.String()) }
    var items []map[string]any; if err:=json.Unmarshal(w.Body.Bytes(),&items); err!=nil { t.Fatal(err) }
    if len(items)!=1 || items[0]["observation_id"]!="src-case-1" { t.Fatalf("unexpected catalog: %s",w.Body.String()) }
}
