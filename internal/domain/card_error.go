package domain

import (
	"errors"
	"fmt"
)

// ErrCardAPINotReady : les API de lecture des cartes ne sont pas initialisées
var ErrCardAPINotReady = errors.New("API SSV non initialisées")

// CardError : lecture de carte impossible, une action de l'utilisateur est attendue
type CardError struct {
	Code uint16 // code retour SSV, 0 si l'erreur ne vient pas des API
	Text string
}

func (e *CardError) Error() string { return e.Text }

// CodeText : code retour en hexadécimal, vide si absent
func (e *CardError) CodeText() string {
	if e.Code == 0 {
		return ""
	}
	return fmt.Sprintf("0x%04X", e.Code)
}
