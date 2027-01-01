package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/MaqsatCR7/assignment2/internal/model"
	"github.com/MaqsatCR7/assignment2/internal/store"
)

// Server holds the dependencies for our HTTP API
type Server struct {
	store     *store.Store[string, string]
	requests  atomic.Int64
	startTime time.Time
	mux       *http.ServeMux
}

// New creates a new Server and registers all routes.
func New(s *store.Store[string, string]) *Server {
	srv := &Server{
		store:     s,
		startTime: time.Now(),
		mux:       http.NewServeMux(),
	}
	srv.routes()
	return srv
}

// routes registers HTTP endpoints using Go 1.22+ method and wildcard patterns.
func (s *Server) routes() {
	s.mux.HandleFunc("POST /data", s.handlePostData)
	s.mux.HandleFunc("GET /data", s.handleGetAllData)
	s.mux.HandleFunc("GET /data/{key}", s.handleGetByKey)
	s.mux.HandleFunc("DELETE /data/{key}", s.handleDeleteByKey)
	s.mux.HandleFunc("GET /stats", s.handleStats)
}

// jsonErrorInterceptor ensures even default http.ServeMux 404/405 responses are returned as JSON.
type jsonErrorInterceptor struct {
	http.ResponseWriter
	intercepted bool
}

func (j *jsonErrorInterceptor) WriteHeader(code int) {
	if (code == http.StatusNotFound || code == http.StatusMethodNotAllowed) &&
		j.Header().Get("Content-Type") != "application/json" {
		j.intercepted = true
		j.Header().Set("Content-Type", "application/json")
		j.Header().Del("Content-Length")
		j.Header().Del("X-Content-Type-Options")
		j.ResponseWriter.WriteHeader(code)
		msg := "not found"
		if code == http.StatusMethodNotAllowed {
			msg = "method not allowed"
		}
		_ = json.NewEncoder(j.ResponseWriter).Encode(model.ErrorResponse{Error: msg})
		return
	}
	j.ResponseWriter.WriteHeader(code)
}

func (j *jsonErrorInterceptor) Write(b []byte) (int, error) {
	if j.intercepted {
		// Discard the plain-text body written by http.ServeMux after our JSON error.
		return len(b), nil
	}
	return j.ResponseWriter.Write(b)
}

// Handler returns the http.Handler wrapped with the request-counting middleware
// and JSON error interception for default http.ServeMux 404/405 responses.
func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requests.Add(1)
		s.mux.ServeHTTP(&jsonErrorInterceptor{ResponseWriter: w}, r)
	})
}

// Requests returns the current total request count safely
func (s *Server) Requests() int64 {
	return s.requests.Load()
}

// KeysCount returns the current number of stored keys
func (s *Server) KeysCount() int {
	return len(s.store.Snapshot())
}

// writeJSON is a helper to send a JSON response with the proper Content-Type header.
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// H1 POST /data
func (s *Server) handlePostData(w http.ResponseWriter, r *http.Request) {
	var kv model.KeyValue
	if err := json.NewDecoder(r.Body).Decode(&kv); err != nil {
		writeJSON(w, http.StatusBadRequest, model.ErrorResponse{Error: "invalid JSON"})
		return
	}
	if kv.Key == "" || kv.Value == "" {
		writeJSON(w, http.StatusBadRequest, model.ErrorResponse{Error: "key and value are required"})
		return
	}
	s.store.Set(kv.Key, kv.Value)
	writeJSON(w, http.StatusCreated, kv)
}

// H2 GET /data
func (s *Server) handleGetAllData(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.store.Snapshot())
}

// H3 GET /data/{key}
func (s *Server) handleGetByKey(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	val, ok := s.store.Get(key)
	if !ok {
		writeJSON(w, http.StatusNotFound, model.ErrorResponse{Error: fmt.Sprintf("key %s not found", key)})
		return
	}
	writeJSON(w, http.StatusOK, model.KeyValue{Key: key, Value: val})
}

// H4: DELETE /data/{key}
func (s *Server) handleDeleteByKey(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	if !s.store.Delete(key) {
		writeJSON(w, http.StatusNotFound, model.ErrorResponse{Error: fmt.Sprintf("key %s not found", key)})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"deleted": key})
}

// H5 GET /stats
func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	uptime := int64(time.Since(s.startTime).Seconds())
	stats := model.StatsResponse{
		Requests:      s.Requests(),
		Keys:          s.KeysCount(),
		UptimeSeconds: uptime,
	}
	writeJSON(w, http.StatusOK, stats)
}
