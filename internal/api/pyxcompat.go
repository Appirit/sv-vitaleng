package api

import (
	"net/http"
	"strings"

	"vitaleng/internal/pyxcompat"
)

// Compatibilité avec le serveur Pyxvital existant
//
//	GET /PYXVITALSHOW?<commande>
//
// La query brute est la commande reçue : une lettre, sans distinction de casse,
// suivie de données au format imprévisible. Seule la première lettre est testée.
// Chaque commande encapsule une fonction interne de l'orchestrateur ; par défaut
// elle renvoie la commande reçue en entier.
//
// Toutes les commandes travaillent sur la session courante unique
// (pyxcompat.Store), conservée de requête en requête : praticien (CPS),
// paramétrage, patient, mutuelle et actes s'y accumulent jusqu'à la facturation.
// Les commandes sont traitées une à une.

// Commande Pyxvital : reçoit la session courante
type pyxHandler func(w http.ResponseWriter, r *http.Request, ss *pyxcompat.Session)

// Table des commandes Pyxvital reconnues
func (s *Server) pyxCommands() map[string]pyxHandler {
	return map[string]pyxHandler{
		"p": s.pyxReadCPS,     // lecture CPS
		"v": s.pyxReadVitale,  // lecture Vitale
		"a": s.pyxBilling,     // facturation
		"?": s.pyxEngineState, // état du moteur
	}
}

// Aiguille la requête vers la commande demandée, sur la session courante
func (s *Server) pyxShow(w http.ResponseWriter, r *http.Request) {
	command := pyxCommand(r)
	if command == "" {
		http.Error(w, "commande absente", http.StatusBadRequest)
		return
	}
	letter := strings.ToLower(command[:1])
	handler, ok := s.pyxCommands()[letter]
	if !ok {
		http.Error(w, "commande inconnue : "+letter, http.StatusBadRequest)
		return
	}
	s.pyx.With(func(ss *pyxcompat.Session) {
		handler(w, r, ss)
	})
}

// Commande reçue en entier (lettre et données), telle qu'envoyée par le client
func pyxCommand(r *http.Request) string {
	return r.URL.RawQuery
}

// Réponse par défaut : renvoie la commande reçue
func pyxEcho(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(pyxCommand(r)))
}

// p : lecture de la carte CPS -> ss.Situations, puis ss.Input.Practitioner
func (s *Server) pyxReadCPS(w http.ResponseWriter, r *http.Request, ss *pyxcompat.Session) {
	pyxEcho(w, r)
}

// v : lecture de la carte Vitale -> ss.Beneficiaries, puis ss.Input.Beneficiary
func (s *Server) pyxReadVitale(w http.ResponseWriter, r *http.Request, ss *pyxcompat.Session) {
	pyxEcho(w, r)
}

// a : facturation de ss.Input
func (s *Server) pyxBilling(w http.ResponseWriter, r *http.Request, ss *pyxcompat.Session) {
	pyxEcho(w, r)
}

// ? : état du moteur
func (s *Server) pyxEngineState(w http.ResponseWriter, r *http.Request, ss *pyxcompat.Session) {
	pyxEcho(w, r)
}
