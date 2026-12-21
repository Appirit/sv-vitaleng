package api

import (
	"context"
	"errors"
	"net"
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
	orch  *orchestrator.Orchestrator
	ui    *ui
	pin   DebugPIN
	token string // jeton injecté dans la page servie, exigé sur /api/

	ctx  context.Context // parent du contexte des requêtes, annulé par stop
	stop context.CancelFunc
}

// DebugPIN reçoit le code porteur de débogage ; implémenté par pinentry.Preset
type DebugPIN interface {
	Set(pin []byte) error // prend possession de pin
}

func NewServer(o *orchestrator.Orchestrator, pin DebugPIN) *Server {
	s := &Server{orch: o, pin: pin}
	s.ctx, s.stop = context.WithCancel(context.Background())
	s.ui = newUI(s.token)
	return s
}

// Serve répond aux requêtes reçues sur ln (127.0.0.1 uniquement).
// Après /api/quit, renvoie nil une fois toutes les requêtes terminées : les bibliothèques
// natives peuvent alors être déchargées. L'attente est sans limite, car les décharger
// pendant un appel à la carte ferait planter le processus.
func (s *Server) Serve(ln net.Listener) error {
	defer s.stop()
	srv := &http.Server{
		Handler:     s.routes(),
		BaseContext: func(net.Listener) context.Context { return s.ctx },
	}
	stopped := make(chan error, 1)
	go func() {
		<-s.ctx.Done()
		stopped <- srv.Shutdown(context.Background())
	}()
	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return <-stopped
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()

	// fichiers fixes et page
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(web.Static)))
	mux.HandleFunc("GET /{$}", s.ui.page)

	// interface HTMX
	s.ui.routes(mux)

	// API JSON
	mux.HandleFunc("POST /api/cps/read", s.readCPS)
	mux.Handle("POST /api/debug/pin", sameOrigin(s.setDebugPIN))
	mux.Handle("POST /api/quit", sameOrigin(s.quit))
	mux.HandleFunc("POST /api/sessions", s.open)
	mux.HandleFunc("POST /api/sessions/{id}/cards", s.readCards)
	mux.HandleFunc("PUT /api/sessions/{id}/selection", s.selectParties)
	mux.HandleFunc("POST /api/sessions/{id}/rights", s.checkRights)
	mux.HandleFunc("PUT /api/sessions/{id}/input", s.updateInput)
	mux.HandleFunc("POST /api/sessions/{id}/submit", s.submit)
	mux.HandleFunc("DELETE /api/sessions/{id}", s.close)
	return s.guard(mux)
}
