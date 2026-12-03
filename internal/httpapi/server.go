package httpapi

import (
	"net/http"
	"strings"
	"time"

	"gpu-incident-workbench/internal/incident"
)

type Server struct {
	bundle *incident.Bundle
	assets http.Handler
	now    func() time.Time
}

func New(bundle *incident.Bundle, assets http.Handler, now func() time.Time) http.Handler {
	if assets == nil {
		assets = http.NotFoundHandler()
	}
	if now == nil {
		now = time.Now
	}
	server := &Server{bundle: bundle, assets: assets, now: now}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		setSecurityHeaders(w)
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		server.route(w, r)
	})
}

func setSecurityHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
}

func (s *Server) route(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/health" {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}
	if r.URL.Path == "/v1/incidents" {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"incidents": s.bundle.Incidents, "coverage": s.bundle.Coverage,
			"generatedAt": s.bundle.GeneratedAt, "asOf": s.now().UTC(),
		})
		return
	}
	if strings.HasPrefix(r.URL.Path, "/v1/incidents/") {
		id := strings.TrimPrefix(r.URL.Path, "/v1/incidents/")
		if id == "" || strings.Contains(id, "/") {
			writeError(w, http.StatusNotFound, "not_found", "incident not found")
			return
		}
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
			return
		}
		item, found := s.bundle.Find(id)
		if !found {
			writeError(w, http.StatusNotFound, "not_found", "incident not found")
			return
		}
		writeJSON(w, http.StatusOK, item)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/v1/") {
		writeError(w, http.StatusNotFound, "not_found", "API route not found")
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}
	s.assets.ServeHTTP(w, r)
}
