package orchestrator

import (
	"context"
	"errors"
	"sync"

	"vitaleng/internal/domain"
)

var (
	ErrNotFound = errors.New("session inconnue")
	ErrBlocking = errors.New("violations bloquantes : facturation refusée")
	ErrState    = errors.New("étape invalide dans l'état courant")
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

// Ouvre une session avec les paramètres du poste
func (o *Orchestrator) Open() *Session {
	return nil
}

// Lit la CPS seule, hors session : situations de facturation du praticien
func (o *Orchestrator) ReadCPS(ctx context.Context) ([]domain.Practitioner, error) {
	return o.Cards.ReadCPS(ctx)
}

// Lit Vitale et CPS
func (o *Orchestrator) ReadCards(ctx context.Context, id string) (*Session, error) {
	return nil, nil
}

// Sélectionne bénéficiaire et situation de facturation parmi ceux lus
func (o *Orchestrator) Select(id string, beneficiary, situation int) (*Session, error) {
	return nil, nil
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

// Ferme et oublie une session
func (o *Orchestrator) Close(id string) {}
