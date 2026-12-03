// Package server provides a minimal HTTP server shell on top of a
// repository.Repository. Applications embed it and register their own
// routes on top of the shared health/reload/log endpoints.
package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/x2v0/goshell-android/shell/go/pkg/repository"
)

// Server is an HTTP server bound to a single repository.
type Server struct {
	Mux  *http.ServeMux
	Repo repository.Repository
}

// New creates a Server and registers the standard shell endpoints.
// Applications register their own routes on s.Mux afterwards.
func New(repo repository.Repository) *Server {
	s := &Server{Mux: http.NewServeMux(), Repo: repo}
	s.Mux.HandleFunc("/healthz", s.handleHealthz)
	s.Mux.HandleFunc("/readyz", s.handleHealthz)
	s.Mux.HandleFunc("/-/reload", s.handleReload)
	s.Mux.HandleFunc("/-/logs", s.handleLogs)
	return s
}

// Run blocks listening on addr.
func (s *Server) Run(addr string) error {
	log.Printf("listening on %s", addr)
	srv := &http.Server{
		Addr:              addr,
		Handler:           s.Mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	return srv.ListenAndServe()
}

func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":            true,
		"last_modified": s.Repo.LastModified().Format(time.RFC3339),
	})
}

func (s *Server) handleReload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	res := s.Repo.Refresh()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(res)
}

func (s *Server) handleLogs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "goshell: no log buffer in shell server\n")
}
