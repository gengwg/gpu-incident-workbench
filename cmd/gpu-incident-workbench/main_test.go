package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestValidateListenAddress(t *testing.T) {
	for _, address := range []string{"127.0.0.1:8080", "localhost:8080", "[::1]:8080"} {
		if err := validateListenAddress(address); err != nil {
			t.Errorf("%q rejected: %v", address, err)
		}
	}
	for _, address := range []string{"0.0.0.0:8080", ":8080", "192.0.2.1:8080", "example.com:8080", "bad"} {
		if err := validateListenAddress(address); err == nil {
			t.Errorf("%q accepted", address)
		}
	}
}

func TestLoadBundleRejectsInvalidFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "invalid.json")
	if err := os.WriteFile(path, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadBundle(path); err == nil {
		t.Fatal("expected invalid bundle failure")
	}
}

func TestApplicationHandlerServesHealthAndCollection(t *testing.T) {
	bundle, err := loadBundle("../../examples/incidents.json")
	if err != nil {
		t.Fatal(err)
	}
	handler := applicationHandler(bundle)
	for _, path := range []string{"/health", "/v1/incidents", "/"} {
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, path, nil))
		if rr.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", path, rr.Code, rr.Body.String())
		}
	}
}
