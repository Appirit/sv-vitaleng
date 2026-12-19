package api

import (
	"net/http"

	"vitaleng/internal/orchestrator"
	"vitaleng/web"
)

// Serveur HTTP local : UI et API sur la même origine
type Server struct {
	addr  string
	orch  *orchestrator.Orchestrator
	token string // jeton injecté dans la page servie, exigé sur /api/
}

func NewServer(addr string, o *orchestrator.Orchestrator) *Server {
	return &Server{addr: addr, orch: o}
}

// Écoute sur 127.0.0.1 uniquement
func (s *Server) ListenAndServe() error {
	return http.ListenAndServe(s.addr, s.routes())
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(web.Files))
	mux.HandleFunc("POST /api/sessions", s.open)
	mux.HandleFunc("POST /api/sessions/{id}/cards", s.readCards)
	mux.HandleFunc("PUT /api/sessions/{id}/selection", s.selectParties)
	mux.HandleFunc("POST /api/sessions/{id}/rights", s.checkRights)
	mux.HandleFunc("PUT /api/sessions/{id}/input", s.updateInput)
	mux.HandleFunc("POST /api/sessions/{id}/submit", s.submit)
	mux.HandleFunc("DELETE /api/sessions/{id}", s.close)
	return s.guard(mux)
}
