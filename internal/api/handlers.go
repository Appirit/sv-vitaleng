package api

import "net/http"

// Handlers : décodent le DTO, appellent l'orchestrateur, encodent la réponse

func (s *Server) open(w http.ResponseWriter, r *http.Request)          {}
func (s *Server) readCards(w http.ResponseWriter, r *http.Request)     {}
func (s *Server) selectParties(w http.ResponseWriter, r *http.Request) {}
func (s *Server) checkRights(w http.ResponseWriter, r *http.Request)   {}
func (s *Server) updateInput(w http.ResponseWriter, r *http.Request)   {}
func (s *Server) submit(w http.ResponseWriter, r *http.Request)        {}
func (s *Server) close(w http.ResponseWriter, r *http.Request)         {}
