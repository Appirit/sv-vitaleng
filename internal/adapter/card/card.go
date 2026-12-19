package card

import (
	"context"

	"vitaleng/internal/domain"
)

// Lecture Vitale / CPS via les wrappers.
// PC/SC et API SV non réentrants : une goroutine propriétaire sérialise les accès.
type Reader struct {
	cmds chan func()
}

func New() *Reader {
	r := &Reader{cmds: make(chan func())}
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
	return nil, nil
}

// Lit la CPS : une entrée par situation de facturation
func (r *Reader) ReadCPS(ctx context.Context) ([]domain.Practitioner, error) {
	return nil, nil
}
