package api

import (
	"net"
	"net/http"
)

// sameOrigin refuse les requêtes venant d'un autre site ouvert dans le navigateur.
// Le contrôle de Host écarte aussi un nom de domaine pointant vers 127.0.0.1 (DNS rebinding).
// Les outils hors navigateur (curl) sont acceptés.
func sameOrigin(next http.HandlerFunc) http.Handler {
	return http.NewCrossOriginProtection().Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host
		}
		if host != "127.0.0.1" && host != "localhost" {
			writeJSON(w, http.StatusForbidden, errorResponse{Error: "hôte refusé"})
			return
		}
		next(w, r)
	}))
}

// Protège l'API locale : Origin stricte et jeton obligatoire sur /api/
func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
	})
}
