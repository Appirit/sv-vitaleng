package orchestrator

import (
	"context"
	"crypto/rand"
	"errors"
	"slices"
	"sync"

	"vitaleng/internal/domain"
)

var (
	ErrNotFound    = errors.New("session inconnue")
	ErrBlocking    = errors.New("violations bloquantes : facturation refusée")
	ErrState       = errors.New("étape invalide dans l'état courant")
	ErrBeneficiary = errors.New("bénéficiaire absent de la carte Vitale lue")
	ErrSituation   = errors.New("situation absente de la CPS lue")
)

// Dépendances injectées par cmd
type Deps struct {
	Cards     CardReader
	Rights    RightsChecker
	Evaluator Evaluator
	Biller    Biller
	Settings  domain.BillingSettings
}

// Orchestrateur : enchaîne le flux, seul détenteur de l'état
type Orchestrator struct {
	Deps
	mu       sync.Mutex
	sessions map[string]*Session
}

func New(d Deps) *Orchestrator {
	return &Orchestrator{Deps: d, sessions: map[string]*Session{}}
}

// Ouvre une session
func (o *Orchestrator) Open() Session {
	s := &Session{ID: rand.Text()}
	o.mu.Lock()
	defer o.mu.Unlock()
	o.sessions[s.ID] = s
	return *s
}

// get renvoie une session encore modifiable ; o.mu doit être tenu
func (o *Orchestrator) get(id string) (*Session, error) {
	s := o.sessions[id]
	if s == nil {
		return nil, ErrNotFound
	}
	if s.State == StateSubmitted {
		return nil, ErrState
	}
	return s, nil
}

// Lit la CPS seule, hors session : situations de facturation du praticien
func (o *Orchestrator) ReadCPS(ctx context.Context) ([]domain.Practitioner, error) {
	return o.Cards.ReadCPS(ctx)
}

// Lit la carte Vitale seule, hors session : bénéficiaires et droits inscrits sur la carte
func (o *Orchestrator) ReadVitale(ctx context.Context) ([]domain.Beneficiary, error) {
	return o.Cards.ReadVitale(ctx)
}

// Lit le seul n° de série de la carte Vitale, hors session
func (o *Orchestrator) ReadVitaleSerialNum(ctx context.Context) (string, error) {
	return o.Cards.ReadVitaleSerialNum(ctx)
}

// Lit CPS et Vitale, et choisit d'office un bénéficiaire ou une situation unique.
// Une nouvelle lecture remplace les cartes et la sélection ; si elle échoue, la session est inchangée.
func (o *Orchestrator) ReadCards(ctx context.Context, id string) (Session, error) {
	o.mu.Lock()
	_, err := o.get(id)
	o.mu.Unlock()
	if err != nil {
		return Session{}, err
	}

	// sans verrou : le code porteur peut être demandé à l'écran
	situations, err := o.Cards.ReadCPS(ctx)
	if err != nil {
		return Session{}, err
	}
	beneficiaries, err := o.Cards.ReadVitale(ctx)
	if err != nil {
		return Session{}, err
	}

	o.mu.Lock()
	defer o.mu.Unlock()
	s, err := o.get(id) // la session a pu être fermée pendant la lecture
	if err != nil {
		return Session{}, err
	}
	s.State = StateCardsRead
	s.Situations, s.Beneficiaries = situations, beneficiaries
	s.Situation, s.Beneficiary = nil, nil
	if len(situations) == 1 {
		s.Situation = &situations[0]
	}
	if len(beneficiaries) == 1 {
		s.Beneficiary = &beneficiaries[0]
	}
	return *s, nil
}

// Sélectionne le bénéficiaire (rang sur la Vitale) et la situation (n° logique 2.1 de la CPS) parmi ceux lus.
// nil : choix précédent conservé. En cas d'erreur, aucun des deux choix n'est modifié.
func (o *Orchestrator) Select(id string, rang, situationNum *int) (Session, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	s, err := o.get(id)
	if err != nil {
		return Session{}, err
	}
	if s.State < StateCardsRead {
		return Session{}, ErrState
	}
	beneficiary, situation := s.Beneficiary, s.Situation
	if rang != nil {
		i := slices.IndexFunc(s.Beneficiaries, func(b domain.Beneficiary) bool { return b.Rang == *rang })
		if i < 0 {
			return Session{}, ErrBeneficiary
		}
		beneficiary = &s.Beneficiaries[i]
	}
	if situationNum != nil {
		i := slices.IndexFunc(s.Situations, func(p domain.Practitioner) bool { return p.SituationNum == *situationNum })
		if i < 0 {
			return Session{}, ErrSituation
		}
		situation = &s.Situations[i]
	}
	if beneficiary != s.Beneficiary || situation != s.Situation {
		s.State = StateCardsRead // les droits vérifiés ne valent que pour l'ancien choix
	}
	s.Beneficiary, s.Situation = beneficiary, situation
	return *s, nil
}

// Consulte ADRi pour le bénéficiaire sélectionné
func (o *Orchestrator) CheckRights(ctx context.Context, id string) (*Session, error) {
	return nil, nil
}

// Met à jour la saisie, renvoie violations et consignes (appel UI, avec debounce)
func (o *Orchestrator) UpdateInput(id string, acts []domain.Act, thirdParty bool) (domain.Result, error) {
	return domain.Result{}, nil
}

// Réévalue avec autorité puis facture ; refuse si violation bloquante.
// Ne jamais réutiliser Session.Last : toujours réévaluer ici.
func (o *Orchestrator) Submit(ctx context.Context, id string) (domain.Receipt, error) {
	return domain.Receipt{}, nil
}

// Ferme une session et oublie ses données
func (o *Orchestrator) Close(id string) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.sessions[id] == nil {
		return ErrNotFound
	}
	delete(o.sessions, id)
	return nil
}
