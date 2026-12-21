// Package pinentry : saisie locale du code porteur CPS.
//
// Le code est saisi dans une fenêtre native ouverte par le processus local
// lui-même : il ne transite jamais par l'UI web (ni HTTP, ni HTMX, ni le
// navigateur). Il n'est jamais journalisé et l'appelant doit l'effacer
// (Wipe) dès qu'il n'en a plus besoin.
package pinentry

import (
	"errors"
	"runtime"
)

var (
	ErrCanceled    = errors.New("saisie du code porteur annulée")
	ErrUnsupported = errors.New("saisie locale du code porteur non disponible sur ce système")
)

// Demande de code porteur
type Request struct {
	Title   string // titre de la fenêtre
	Prompt  string // invite affichée au-dessus du champ
	Retries int    // essais restants avant blocage de la carte ; <= 0 : inconnu
	MinLen  int    // longueur minimale (défaut 4)
	MaxLen  int    // longueur maximale (défaut 4)
}

// Code porteur CPS : 4 chiffres
func (r Request) withDefaults() Request {
	if r.Title == "" {
		r.Title = "Code porteur CPS"
	}
	if r.Prompt == "" {
		r.Prompt = "Saisissez le code porteur de votre carte CPS."
	}
	if r.MinLen <= 0 {
		r.MinLen = 4
	}
	if r.MaxLen < r.MinLen {
		r.MaxLen = r.MinLen
	}
	return r
}

// Contrôle une saisie : uniquement des chiffres, longueur dans les bornes
func (r Request) valid(n int, digit func(i int) bool) bool {
	if n < r.MinLen || n > r.MaxLen {
		return false
	}
	for i := range n {
		if !digit(i) {
			return false
		}
	}
	return true
}

// Valid contrôle le format d'un code porteur CPS, sans le présenter à la carte
func Valid(pin []byte) bool {
	return Request{}.withDefaults().valid(len(pin), func(i int) bool { return pin[i] >= '0' && pin[i] <= '9' })
}

// Efface le code porteur en mémoire (au mieux : le GC a pu en faire des copies)
func Wipe(b []byte) {
	for i := range b {
		b[i] = 0
	}
	runtime.KeepAlive(b)
}

// Dialog : fenêtre native de saisie, une seule ouverte à la fois
type Dialog struct{}

func New() *Dialog { return &Dialog{} }
