package api

import (
	"fmt"
	"time"

	"vitaleng/internal/domain"
)

// DTO JSON : contrat de l'API sans état.
// Les données lues par le serveur (cartes, ADRi) sont renvoyées en clair pour
// affichage, accompagnées d'un jeton scellé (seal.go) que le client renvoie tel
// quel pour évaluer ou facturer.
// À faire : DTO dédiés pour praticien et bénéficiaire, découplés du domaine.

// Format des dates échangées
const dateLayout = "2006-01-02"

// Donnée lue par le serveur : contenu en clair et jeton à renvoyer
type sealed[T any] struct {
	Data  T      `json:"data"`
	Token string `json:"token"`
}

// POST /api/cps
type cpsResponse struct {
	Situations []sealed[domain.Practitioner] `json:"situations"`
}

// POST /api/vitale
type vitaleResponse struct {
	Beneficiaries []sealed[domain.Beneficiary] `json:"beneficiaries"`
}

// POST /api/rights ; réponse : sealed[domain.Beneficiary]
type rightsRequest struct {
	Beneficiary string `json:"beneficiary"` // jeton du bénéficiaire
	Date        string `json:"date"`        // date des soins, vide = aujourd'hui
}

// POST /api/evaluate et /api/submit
type invoiceRequest struct {
	Practitioner string   `json:"practitioner"` // jeton de la situation choisie
	Beneficiary  string   `json:"beneficiary"`  // jeton du bénéficiaire choisi
	Date         string   `json:"date"`         // date des soins, vide = aujourd'hui
	Acts         []actDTO `json:"acts"`
	ThirdParty   bool     `json:"thirdParty"`
}

type actDTO struct {
	Code      string   `json:"code"`
	Date      string   `json:"date"` // vide = date des soins
	Quantity  int      `json:"quantity"`
	CoefX100  int      `json:"coefX100"`
	Modifiers []string `json:"modifiers"`
	FeeCents  int64    `json:"feeCents"`
}

type errorResponse struct {
	Error string `json:"error"`
}

// Date de la requête ; vide = aujourd'hui
func parseDate(s string, today time.Time) (time.Time, error) {
	if s == "" {
		y, m, d := today.Date()
		return time.Date(y, m, d, 0, 0, 0, 0, time.Local), nil
	}
	t, err := time.ParseInLocation(dateLayout, s, time.Local)
	if err != nil {
		return time.Time{}, fmt.Errorf("date invalide : %q", s)
	}
	return t, nil
}

// Acte du domaine ; un acte sans date prend la date des soins
func (a actDTO) toDomain(refDate time.Time) (domain.Act, error) {
	date := refDate
	if a.Date != "" {
		d, err := parseDate(a.Date, refDate)
		if err != nil {
			return domain.Act{}, err
		}
		date = d
	}
	return domain.Act{
		Code:      a.Code,
		Date:      date,
		Quantity:  a.Quantity,
		Coef:      domain.Coef(a.CoefX100),
		Modifiers: a.Modifiers,
		Fee:       domain.Cents(a.FeeCents),
	}, nil
}
