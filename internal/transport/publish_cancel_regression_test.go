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

func TestCanceledPublishDoesNotCreatePublicRecord(t *testing.T) {
    r := transport.NewRouter(app.New())
    for _, request := range []struct{ path, body string }{
        {"/v1/observations", `{"id":"cancel-publish","source":"ridge","summary":"signal","latitude":1,"longitude":2}`},
        {"/v1/observations/cancel-publish/classify", `{"label":"blue","confidence":0.9}`},
    } {
        req := httptest.NewRequest(http.MethodPost, request.path, strings.NewReader(request.body))
        req.Header.Set("Content-Type", "application/json")
        w := httptest.NewRecorder(); r.ServeHTTP(w, req)
        if w.Code >= 300 { t.Fatalf("setup %s: %d %s", request.path, w.Code, w.Body.String()) }
    }
    ctx, cancel := context.WithCancel(context.Background()); cancel()
    req := httptest.NewRequest(http.MethodPost, "/v1/observations/cancel-publish/publish", nil).WithContext(ctx)
    w := httptest.NewRecorder(); r.ServeHTTP(w, req)
    if w.Code < 300 { t.Fatalf("canceled publish succeeded: %d %s", w.Code, w.Body.String()) }
    catalog := httptest.NewRecorder()
    r.ServeHTTP(catalog, httptest.NewRequest(http.MethodGet, "/v1/catalog?label=blue", nil))
    if strings.Contains(catalog.Body.String(), "cancel-publish") { t.Fatalf("canceled publish leaked into catalog: %s", catalog.Body.String()) }
}
