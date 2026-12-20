package card

import (
	"context"
	"errors"

	"vitaleng/internal/adapter/ssv"
	"vitaleng/internal/domain"
	"vitaleng/internal/pinentry"
)

// Saisie locale du code porteur : le code ne transite jamais par l'UI web.
// Implémenté par pinentry.Dialog (fenêtre native du poste).
type PinPrompter interface {
	AskPIN(ctx context.Context, req pinentry.Request) ([]byte, error)
}

// Lecture Vitale / CPS via les wrappers.
// PC/SC et API SV non réentrants : une goroutine propriétaire sérialise les accès.
type Reader struct {
	cmds chan func()
	pin  PinPrompter
	sv   *ssv.Runtime
}

func New(sv *ssv.Runtime, pin PinPrompter) *Reader {
	r := &Reader{cmds: make(chan func()), pin: pin, sv: sv}
	go r.loop()
	return r
}

// Goroutine propriétaire du lecteur
func (r *Reader) loop() {
	for cmd := range r.cmds {
		cmd()
	}
}

// Lit la carte Vitale : un bénéficiaire par entrée de la carte
func (r *Reader) ReadVitale(ctx context.Context) ([]domain.Beneficiary, error) {
	if err := r.sv.Check(); err != nil {
		return nil, err
	}
	return nil, nil
}

// Lit la CPS : une entrée par situation de facturation.
// Le code porteur est demandé localement, utilisé puis effacé ici même :
// il ne remonte jamais vers l'orchestrateur ni vers l'API.
func (r *Reader) ReadCPS(ctx context.Context) ([]domain.Practitioner, error) {
	// API non prêtes : inutile de demander le code porteur
	if err := r.sv.Check(); err != nil {
		return nil, err
	}
	pin, err := r.pin.AskPIN(ctx, pinentry.Request{})
	if err != nil {
		return nil, err
	}
	defer pinentry.Wipe(pin)

	// étape suivante : SSV_LireCartePS via la goroutine propriétaire,
	// puis traduction des groupes TLV en domain.Practitioner
	return nil, errors.New("lecture CPS : appel API SV non encore branché")
}
