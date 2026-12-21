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

// ErrVirtualCardNotFound : fichier de carte virtuelle absent du dossier de travail des API SSV
var ErrVirtualCardNotFound = errors.New("carte virtuelle inexistante dans le RepertoireTravail du sesam.ini")

// ErrInvalidVirtualCard : nom de carte virtuelle refusé
var ErrInvalidVirtualCard = errors.New("nom de carte virtuelle incorrect : nom de fichier simple attendu, ex. 0115.in")
