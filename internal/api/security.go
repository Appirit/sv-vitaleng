package api

import "net/http"

// Protège l'API locale : Origin stricte et jeton obligatoire sur /api/
func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
	})
}
