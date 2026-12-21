package pinentry

import (
	"context"
	"errors"
	"sync"
)

// Prompter : demande de code porteur
type Prompter interface {
	AskPIN(ctx context.Context, req Request) ([]byte, error)
}

var ErrFormat = errors.New("le code porteur doit comporter 4 chiffres")

// Preset répond à la première demande avec un code fixé à l'avance, puis passe la main à next.
// Débogage uniquement. Le code n'est donné qu'une fois : erroné, il n'est jamais représenté à la carte.
type Preset struct {
	mu   sync.Mutex
	pin  []byte
	next Prompter
}

// NewPreset prend possession de pin ; vide : passe la main à next dès la première demande
func NewPreset(pin []byte, next Prompter) *Preset {
	return &Preset{pin: pin, next: next}
}

// Set fixe le code de la prochaine demande et efface le précédent ; vide : efface seulement.
// Prend possession de pin, effacé aussi s'il est refusé.
func (p *Preset) Set(pin []byte) error {
	if len(pin) > 0 && !Valid(pin) {
		Wipe(pin)
		return ErrFormat
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	Wipe(p.pin)
	p.pin = pin
	return nil
}

// AskPIN : comme pour Dialog, le code renvoyé appartient à l'appelant, qui doit l'effacer (Wipe)
func (p *Preset) AskPIN(ctx context.Context, req Request) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	p.mu.Lock()
	pin := p.pin
	p.pin = nil
	p.mu.Unlock()
	if len(pin) > 0 {
		return pin, nil
	}
	return p.next.AskPIN(ctx, req)
}
