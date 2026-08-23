package transport_test

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
    "example.com/expedition-observation-hub/internal/app"
)

func TestInternalObservationListIncludesPending(t *testing.T) {
    h := app.New().Handler()
    r := httptest.NewRequest(http.MethodPost, "/v1/observations", bytes.NewBufferString(`{"id":"pending-list-1","source":"east-pass","summary":"clear stable signal","latitude":12,"longitude":44}`))
    r.Header.Set("Content-Type", "application/json")
    w := httptest.NewRecorder(); h.ServeHTTP(w, r)
    if w.Code != http.StatusCreated { t.Fatalf("intake=%d %s", w.Code, w.Body.String()) }
    req := httptest.NewRequest(http.MethodGet, "/v1/observations", nil)
    w = httptest.NewRecorder(); h.ServeHTTP(w, req)
    if w.Code != http.StatusOK { t.Fatalf("list=%d %s", w.Code, w.Body.String()) }
    var items []map[string]any
    if err := json.Unmarshal(w.Body.Bytes(), &items); err != nil { t.Fatal(err) }
    if len(items) != 1 || items[0]["id"] != "pending-list-1" { t.Fatalf("list=%s", w.Body.String()) }
    req = httptest.NewRequest(http.MethodGet, "/v1/catalog", nil)
    w = httptest.NewRecorder(); h.ServeHTTP(w, req)
    if w.Code != http.StatusOK { t.Fatalf("catalog=%d %s", w.Code, w.Body.String()) }
    var pubs []map[string]any
    if err := json.Unmarshal(w.Body.Bytes(), &pubs); err != nil { t.Fatal(err) }
    if len(pubs) != 0 { t.Fatalf("catalog leaked pending=%s", w.Body.String()) }
}
