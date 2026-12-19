package api

import (
	"net/http"

	"vitaleng/internal/orchestrator"
	"vitaleng/web"
)

// Serveur HTTP local : UI et API sur la même origine
//
//	/static/...  fichiers fixes (htmx, script, feuille de style)
//	/            page de saisie (HTML)
//	/ui/...      fragments HTMX (HTML)       -> ui.go
//	/api/...     API JSON                    -> handlers.go
//
// Les deux familles appellent le même orchestrateur ; seul le format change.
type Server struct {
	addr  string
	orch  *orchestrator.Orchestrator
	ui    *ui
	token string // jeton injecté dans la page servie, exigé sur /api/
}

func NewServer(addr string, o *orchestrator.Orchestrator) *Server {
	s := &Server{addr: addr, orch: o}
	s.ui = newUI(s.token)
	return s
}

// Écoute sur 127.0.0.1 uniquement
func (s *Server) ListenAndServe() error {
	return http.ListenAndServe(s.addr, s.routes())
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()

	// fichiers fixes et page
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(web.Static)))
	mux.HandleFunc("GET /{$}", s.ui.page)

	// interface HTMX
	s.ui.routes(mux)

	// API JSON
	mux.HandleFunc("POST /api/sessions", s.open)
	mux.HandleFunc("POST /api/sessions/{id}/cards", s.readCards)
	mux.HandleFunc("PUT /api/sessions/{id}/selection", s.selectParties)
	mux.HandleFunc("POST /api/sessions/{id}/rights", s.checkRights)
	mux.HandleFunc("PUT /api/sessions/{id}/input", s.updateInput)
	mux.HandleFunc("POST /api/sessions/{id}/submit", s.submit)
	mux.HandleFunc("DELETE /api/sessions/{id}", s.close)
	return s.guard(mux)
}
