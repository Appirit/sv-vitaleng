// Package pyxcompat détient l'état exigé par le protocole Pyxvital : le client
// existant envoie ses commandes une à une (lecture CPS, lecture Vitale, saisie
// des actes, ADRi, facturation) et compte sur le serveur pour s'en souvenir.
// L'API JSON, elle, reste sans état.
package pyxcompat

import (
	"sync"

	"vitaleng/internal/domain"
)

// Session : la facture en cours, enrichie au fil des commandes reçues.
// Input porte tout ce qui est nécessaire à la facturation :
//
//	Input.Settings         paramétrage du praticien (poste)
//	Input.Practitioner     praticien, identifié par sa CPS
//	Input.Beneficiary      patient
//	Input.Beneficiary.AMC  mutuelle
//	Input.Acts             actes à facturer
type Session struct {
	Situations    []domain.Practitioner // lues sur la CPS, au choix
	Beneficiaries []domain.Beneficiary  // lus sur la carte Vitale, au choix
	RightsChecked bool                  // ADRi consulté pour Input.Beneficiary
	Input         domain.EvaluationInput
	Last          domain.Result // dernière évaluation (indicative)
}

// Store : détient la session courante, unique à un moment donné
type Store struct {
	mu       sync.Mutex
	settings domain.BillingSettings // paramètres du poste, repris à chaque nouvelle session
	current  *Session
}

func NewStore(settings domain.BillingSettings) *Store {
	return &Store{settings: settings}
}

// Exécute fn sur la session courante, conservée de requête en requête.
// La session est créée au premier appel avec les paramètres du poste.
// fn s'exécute sous verrou : les commandes sont traitées une à une.
func (s *Store) With(fn func(*Session)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.current == nil {
		s.current = &Session{Input: domain.EvaluationInput{Settings: s.settings}}
	}
	fn(s.current)
}

// Abandonne la session courante ; la suivante repartira des paramètres du poste
func (s *Store) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.current = nil
}
