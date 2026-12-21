package api

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"vitaleng/internal/domain"
)

// Handlers : décodent le DTO, appellent l'orchestrateur, encodent la réponse

// Lit la CPS insérée ; ouvre la fenêtre de saisie du code porteur sur le poste si la carte l'exige
func (s *Server) readCPS(w http.ResponseWriter, r *http.Request) {
	situations, err := s.orch.ReadCPS(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newCPSResponse(situations))
}

// Fixe le code porteur présenté à la prochaine demande : débogage uniquement.
// Le code n'est jamais journalisé ni renvoyé, et les copies faites ici sont effacées.
func (s *Server) setDebugPIN(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 256))
	defer clear(body)
	// RawMessage et non string : effaçable
	var req struct {
		PIN json.RawMessage `json:"pin"`
	}
	if err == nil {
		err = json.Unmarshal(body, &req)
	}
	defer clear(req.PIN)
	n := len(req.PIN)
	if err != nil || n < 2 || req.PIN[0] != '"' {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: `corps attendu : {"pin": "4 chiffres"}`})
		return
	}
	if err := s.pin.Set(append([]byte(nil), req.PIN[1:n-1]...)); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}
	log.Print("DEBUG: PIN set by /api/debug/pin")
	w.WriteHeader(http.StatusNoContent)
}

// Arrête le serveur : la réponse part, puis Serve attend la fin des requêtes en cours.
// Leur contexte est annulé, ce qui ferme une éventuelle fenêtre de saisie du code porteur.
func (s *Server) quit(w http.ResponseWriter, r *http.Request) {
	log.Print("quit requested by /api/quit")
	w.WriteHeader(http.StatusNoContent)
	s.stop()
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Print(err)
	}
}

// 503 : API SSV non initialisées ; 409 : action attendue sur la carte ; 500 : autre erreur
func writeError(w http.ResponseWriter, err error) {
	var cardErr *domain.CardError
	switch {
	case errors.Is(err, domain.ErrCardAPINotReady):
		writeJSON(w, http.StatusServiceUnavailable, errorResponse{Error: err.Error()})
	case errors.As(err, &cardErr):
		writeJSON(w, http.StatusConflict, errorResponse{Error: cardErr.Text, Code: cardErr.CodeText()})
	default:
		log.Print(err)
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: err.Error()})
	}
}

func (s *Server) open(w http.ResponseWriter, r *http.Request)          {}
func (s *Server) readCards(w http.ResponseWriter, r *http.Request)     {}
func (s *Server) selectParties(w http.ResponseWriter, r *http.Request) {}
func (s *Server) checkRights(w http.ResponseWriter, r *http.Request)   {}
func (s *Server) updateInput(w http.ResponseWriter, r *http.Request)   {}
func (s *Server) submit(w http.ResponseWriter, r *http.Request)        {}
func (s *Server) close(w http.ResponseWriter, r *http.Request)         {}
