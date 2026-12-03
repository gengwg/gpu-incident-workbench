package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"gpu-incident-workbench/internal/httpapi"
	"gpu-incident-workbench/internal/incident"
	"gpu-incident-workbench/web"
)

var testNow = time.Date(2026, 12, 2, 12, 30, 0, 0, time.UTC)

func testHandler(t *testing.T) (http.Handler, *incident.Bundle) {
	t.Helper()
	input, err := os.Open("../../examples/incidents.json")
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	bundle, err := incident.Load(input)
	if err != nil {
		t.Fatal(err)
	}
	return httpapi.New(bundle, web.Assets(), func() time.Time { return testNow }), bundle
}

func request(t *testing.T, handler http.Handler, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, httptest.NewRequest(method, path, nil))
	return rr
}

func assertSecurityHeaders(t *testing.T, rr *httptest.ResponseRecorder) {
	t.Helper()
	if !strings.Contains(rr.Header().Get("Content-Security-Policy"), "default-src 'self'") {
		t.Fatal("missing CSP")
	}
	if rr.Header().Get("Referrer-Policy") != "no-referrer" || rr.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("missing referrer/nosniff headers")
	}
}

func TestCollectionAndDetail(t *testing.T) {
	handler, bundle := testHandler(t)
	before := *bundle
	rr := request(t, handler, http.MethodGet, "/v1/incidents")
	if rr.Code != http.StatusOK {
		t.Fatalf("collection: %d %s", rr.Code, rr.Body.String())
	}
	assertSecurityHeaders(t, rr)
	var collection struct {
		Incidents   []incident.Incident `json:"incidents"`
		Coverage    []incident.Coverage `json:"coverage"`
		GeneratedAt time.Time           `json:"generatedAt"`
		AsOf        time.Time           `json:"asOf"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &collection); err != nil {
		t.Fatal(err)
	}
	if len(collection.Incidents) != 3 || len(collection.Coverage) == 0 || !collection.AsOf.Equal(testNow) || !collection.GeneratedAt.Equal(bundle.GeneratedAt) {
		t.Fatalf("unexpected collection: %#v", collection)
	}
	rr = request(t, handler, http.MethodGet, "/v1/incidents/incident-example-001")
	if rr.Code != http.StatusOK {
		t.Fatalf("detail: %d", rr.Code)
	}
	var detail incident.Incident
	if err := json.Unmarshal(rr.Body.Bytes(), &detail); err != nil {
		t.Fatal(err)
	}
	if detail.ID != "incident-example-001" || detail.LinkedRecord == nil {
		t.Fatalf("unexpected detail: %#v", detail)
	}
	if !reflect.DeepEqual(before, *bundle) {
		t.Fatal("reads mutated the bundle")
	}
}

func TestErrorsAndWriteMethodsAreReadOnly(t *testing.T) {
	handler, _ := testHandler(t)
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			rr := request(t, handler, method, "/v1/incidents/incident-example-001")
			if rr.Code != http.StatusMethodNotAllowed {
				t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String())
			}
			assertErrorEnvelope(t, rr, "method_not_allowed")
		})
	}
	rr := request(t, handler, http.MethodGet, "/v1/incidents/does-not-exist")
	if rr.Code != http.StatusNotFound {
		t.Fatalf("missing detail: %d", rr.Code)
	}
	assertErrorEnvelope(t, rr, "not_found")
}

func TestHealthAndStaticAssets(t *testing.T) {
	handler, _ := testHandler(t)
	for _, path := range []string{"/health", "/", "/favicon.svg"} {
		t.Run(path, func(t *testing.T) {
			rr := request(t, handler, http.MethodGet, path)
			if rr.Code != http.StatusOK {
				t.Fatalf("%s: %d %s", path, rr.Code, rr.Body.String())
			}
			assertSecurityHeaders(t, rr)
			if path == "/" && !strings.Contains(rr.Body.String(), "<title>GPU Incident Workbench</title>") {
				t.Fatal("static title missing")
			}
			if path == "/favicon.svg" && !strings.Contains(rr.Header().Get("Content-Type"), "image/svg+xml") {
				t.Fatal("favicon content type")
			}
		})
	}
	rr := request(t, handler, http.MethodGet, "/missing")
	if rr.Code != http.StatusNotFound {
		t.Fatalf("static missing: %d", rr.Code)
	}
}

func assertErrorEnvelope(t *testing.T, rr *httptest.ResponseRecorder, code string) {
	t.Helper()
	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Error.Code != code || body.Error.Message == "" {
		t.Fatalf("unexpected error: %#v", body)
	}
	assertSecurityHeaders(t, rr)
}
