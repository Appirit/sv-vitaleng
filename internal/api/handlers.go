package api

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"vitaleng/internal/domain"
	"vitaleng/internal/orchestrator"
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

// Lit la carte Vitale insérée, ou la carte virtuelle désignée dans le sesam.ini
func (s *Server) readVitale(w http.ResponseWriter, r *http.Request) {
	beneficiaries, err := s.orch.ReadVitale(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newVitaleResponse(beneficiaries))
}

// Lit le seul n° de série de la carte Vitale du lecteur (jamais la carte virtuelle), sans code porteur
func (s *Server) readVitaleSerialNum(w http.ResponseWriter, r *http.Request) {
	num, err := s.orch.ReadVitaleSerialNum(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, vitaleSerialResponse{SerialNum: num})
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

// Désigne la carte Vitale virtuelle dans le sesam.ini : débogage uniquement
func (s *Server) setVirtualCard(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: `corps attendu : {"name": "0115.in"}`})
		return
	}
	if err := s.virtual.SetVirtualVitale(req.Name); errors.Is(err, domain.ErrInvalidVirtualCard) {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	} else if errors.Is(err, domain.ErrVirtualCardNotFound) {
		writeJSON(w, http.StatusNotFound, errorResponse{Error: err.Error()})
		return
	} else if err != nil {
		writeError(w, err)
		return
	}
	log.Printf("DEBUG: virtual Vitale card %s set by /api/debug/virtuelle", req.Name)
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

// Ouvre une session de facturation
func (s *Server) open(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusCreated, sessionResponse{ID: s.orch.Open().ID})
}

// Lit CPS et Vitale dans la session
func (s *Server) readCards(w http.ResponseWriter, r *http.Request) {
	sess, err := s.orch.ReadCards(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cardsResponse{
		CPS:       newCPSResponse(sess.Situations),
		Vitale:    newVitaleResponse(sess.Beneficiaries),
		Selection: newSelectionResponse(sess),
	})
}

// Choisit le bénéficiaire et la situation de facturation
func (s *Server) selectParties(w http.ResponseWriter, r *http.Request) {
	var req selectionRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	dec.DisallowUnknownFields() // un champ mal orthographié serait pris pour un choix conservé
	if err := dec.Decode(&req); err != nil || req.Beneficiary == nil && req.Situation == nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: `corps attendu : {"beneficiary": rang, "situation": situationNum}, l'un des deux pouvant être omis`})
		return
	}
	sess, err := s.orch.Select(r.PathValue("id"), req.Beneficiary, req.Situation)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newSelectionResponse(sess))
}

// Ferme la session et oublie ses données
func (s *Server) close(w http.ResponseWriter, r *http.Request) {
	if err := s.orch.Close(r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// 503 : API SSV non initialisées ; 409 : action attendue sur la carte ou étape invalide ;
// 404 : session inconnue ; 400 : choix absent de la carte ; 500 : autre erreur
func writeError(w http.ResponseWriter, err error) {
	var cardErr *domain.CardError
	switch {
	case errors.Is(err, domain.ErrCardAPINotReady):
		writeJSON(w, http.StatusServiceUnavailable, errorResponse{Error: err.Error()})
	case errors.Is(err, orchestrator.ErrNotFound):
		writeJSON(w, http.StatusNotFound, errorResponse{Error: err.Error()})
	case errors.Is(err, orchestrator.ErrBeneficiary), errors.Is(err, orchestrator.ErrSituation):
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
	case errors.Is(err, orchestrator.ErrState):
		writeJSON(w, http.StatusConflict, errorResponse{Error: err.Error()})
	case errors.As(err, &cardErr):
		writeJSON(w, http.StatusConflict, errorResponse{Error: cardErr.Text, Code: cardErr.CodeText()})
	default:
		log.Print(err)
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: err.Error()})
	}
}

func (s *Server) checkRights(w http.ResponseWriter, r *http.Request) {}
func (s *Server) updateInput(w http.ResponseWriter, r *http.Request) {}
func (s *Server) submit(w http.ResponseWriter, r *http.Request)      {}
