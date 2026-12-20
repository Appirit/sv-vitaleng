package api

import (
	"net/http"

	"vitaleng/internal/orchestrator"
	"vitaleng/internal/pyxcompat"
	"vitaleng/web"
)

// Serveur HTTP local : UI et API sur la même origine
//
//	/static/...          fichiers fixes (htmx, script, feuille de style)
//	/                    page de saisie (HTML)
//	/ui/...              fragments HTMX (HTML)                 -> ui.go
//	/api/...             API JSON, sans état                   -> handlers.go
//	/PYXVITALSHOW?<cmd>  compatibilité Pyxvital, session unique -> pyxcompat.go
//
// Toutes les familles appellent le même orchestrateur, lui-même sans état.
// Seule la compatibilité Pyxvital conserve une facture en cours (pyxcompat.Store).
type Server struct {
	addr  string
	orch  *orchestrator.Orchestrator
	ui    *ui
	pyx   *pyxcompat.Store // session courante unique de la compatibilité Pyxvital
	seal  *sealer          // scellement des données lues, pour l'API sans état
	token string           // jeton injecté dans la page servie, exigé sur /api/
}

func NewServer(addr string, o *orchestrator.Orchestrator) *Server {
	s := &Server{
		addr: addr,
		orch: o,
		pyx:  pyxcompat.NewStore(o.Settings),
		seal: newSealer(),
	}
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

	// API JSON sans état
	mux.HandleFunc("POST /api/cps", s.readCPS)
	mux.HandleFunc("POST /api/vitale", s.readVitale)
	mux.HandleFunc("POST /api/rights", s.checkRights)
	mux.HandleFunc("POST /api/evaluate", s.evaluate)
	mux.HandleFunc("POST /api/submit", s.submit)

	// compatibilité Pyxvital
	mux.HandleFunc("GET /PYXVITALSHOW", s.pyxShow)
	return s.guard(mux)
}
