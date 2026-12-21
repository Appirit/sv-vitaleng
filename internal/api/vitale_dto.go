package api

import (
	"time"

	"vitaleng/internal/domain"
)

// Contenu de la carte Vitale (PDT-MR-003). Les numéros sont ceux des champs du dictionnaire.
// Dates AAAA-MM-JJ, omises si elles sont absentes de la carte. Les droits sont ceux inscrits
// sur la carte : leur validité à une date donnée n'est pas calculée.
type vitaleResponse struct {
	Card          vitaleCardDTO    `json:"card"`
	Beneficiaries []beneficiaryDTO `json:"beneficiaries"`
}

// Carte et assuré (groupe 101)
type vitaleCardDTO struct {
	CardType    string `json:"cardType"`              // 101.1 R réelle, T test, D démonstration
	SerialNum   string `json:"serialNum"`             // 101.2 sans zéros à gauche
	End         string `json:"end,omitempty"`         // 101.3 fin de validité de la carte
	Porteur     string `json:"porteur"`               // 101.7 A : le NIR est celui de l'assuré, B : de l'ayant droit
	NirNum      string `json:"nirNum"`                // 101.8
	NirCheck    string `json:"nirCheck"`              // 101.9
	Regime      string `json:"regime"`                // libellé du 101.10
	RegimeCode  string `json:"regimeCode"`            // 101.10
	Caisse      string `json:"caisse"`                // 101.11
	Centre      string `json:"centre"`                // 101.12
	GestionCode string `json:"gestionCode,omitempty"` // 101.13
	Gestion     string `json:"gestion,omitempty"`     // libellé du 101.13
}

// Bénéficiaire (groupe 104) et ses droits
type beneficiaryDTO struct {
	Rang           int      `json:"rang"`                // ordre sur la carte, à partir de 1
	LastName       string   `json:"lastName"`            // 104.1 nom usuel
	BirthName      string   `json:"birthName,omitempty"` // 104.2 nom de famille
	FirstName      string   `json:"firstName"`           // 104.3
	Address        []string `json:"address,omitempty"`   // 104.4 à 104.8, lignes non vides
	BirthDate      string   `json:"birthDate"`           // 104.12 peut être lunaire, ex. 1950-19-01
	RangGemellaire string   `json:"rangGemellaire"`      // 104.13
	QualiteCode    int      `json:"qualiteCode"`         // 104.14 0 assuré, 2 conjoint, 6 enfant...
	Qualite        string   `json:"qualite"`             // libellé du 104.14

	// NIR certifié du bénéficiaire
	NirIndividuelNum   string `json:"nirIndividuelNum,omitempty"`   // 104.9
	NirIndividuelCheck string `json:"nirIndividuelCheck,omitempty"` // 104.10
	NirIndividuelDate  string `json:"nirIndividuelDate,omitempty"`  // 104.11 date de certification

	ServiceAMO      serviceAMODTO   `json:"serviceAMO"`
	MedecinTraitant bool            `json:"medecinTraitant"`     // 104.18 déclaration de médecin traitant en carte
	DroitsAMO       *periodDTO      `json:"droitsAMO,omitempty"` // groupe 105 ; omis si la carte n'a aucune date
	Couvertures     []couvertureDTO `json:"couvertures"`
	Mutuelle        *mutuelleDTO    `json:"mutuelle,omitempty"`
	AMC             *amcDTO         `json:"amc,omitempty"`
}

type periodDTO struct {
	Start string `json:"start,omitempty"`
	End   string `json:"end,omitempty"` // omis : sans fin
}

type serviceAMODTO struct {
	Code int `json:"code"` // 104.15 0 aucun, 1 à 3 C2S, 10 sortant de C2S, 11 à 14 ACS
	periodDTO
}

// Période de code couverture (groupe 106)
type couvertureDTO struct {
	periodDTO
	ALDCode string `json:"aldCode"` // 106.3 0 pas d'ALD, 1 à 3 ALD
	Code    string `json:"code"`    // 106.4 code situation
}

// Mutuelle (groupe 107) et ses périodes de droits (groupe 108)
type mutuelleDTO struct {
	ID            string      `json:"id"`                      // 107.1
	Garanties     string      `json:"garanties,omitempty"`     // 107.2
	Traitement    string      `json:"traitement,omitempty"`    // 107.3
	ServicesType  string      `json:"servicesType,omitempty"`  // 107.4
	Services      string      `json:"services,omitempty"`      // 107.5
	AiguillageSTS string      `json:"aiguillageSTS,omitempty"` // 107.6
	Periods       []periodDTO `json:"periods"`
}

// Complémentaire (groupe 109)
type amcDTO struct {
	ID            string `json:"id"`                 // 109.1 n° B2
	NumEDI        string `json:"numEDI,omitempty"`   // 109.2
	Adherent      string `json:"adherent,omitempty"` // 109.3
	Traitement    string `json:"traitement"`         // 109.4
	periodDTO            // 109.5 et 109.6
	Routing       string `json:"routing"`                 // 109.7
	HostID        string `json:"hostId"`                  // 109.8
	Domain        string `json:"domain,omitempty"`        // 109.9
	AiguillageSTS string `json:"aiguillageSTS,omitempty"` // 109.10
	ServicesType  string `json:"servicesType,omitempty"`  // 109.11
	Services      string `json:"services,omitempty"`      // 109.12
}

func newVitaleResponse(list []domain.Beneficiary) vitaleResponse {
	resp := vitaleResponse{Beneficiaries: make([]beneficiaryDTO, 0, len(list))}
	if len(list) > 0 { // même carte pour tous les bénéficiaires
		b := list[0]
		resp.Card = vitaleCardDTO{
			CardType:    string(b.Vitale.Type),
			SerialNum:   b.Vitale.SerialNum,
			End:         formatDate(b.Vitale.End),
			Porteur:     string(b.Porteur),
			NirNum:      b.NirNum,
			NirCheck:    b.NirCheck,
			RegimeCode:  b.Vitale.RegimeCode,
			Regime:      b.Vitale.Regime,
			Caisse:      b.Vitale.Caisse,
			Centre:      b.Vitale.Centre,
			GestionCode: b.Vitale.GestionCode,
			Gestion:     b.Vitale.Gestion,
		}
	}
	for _, b := range list {
		resp.Beneficiaries = append(resp.Beneficiaries, newBeneficiaryDTO(b))
	}
	return resp
}

func newBeneficiaryDTO(b domain.Beneficiary) beneficiaryDTO {
	dto := beneficiaryDTO{
		Rang:               b.Rang,
		LastName:           b.LastName,
		BirthName:          b.BirthName,
		FirstName:          b.FirstName,
		Address:            b.Address,
		BirthDate:          b.BirthDate,
		RangGemellaire:     b.RangGemellaire,
		QualiteCode:        b.QualiteCode,
		Qualite:            b.Qualite,
		NirIndividuelNum:   b.NirIndividuelNum,
		NirIndividuelCheck: b.NirIndividuelCheck,
		NirIndividuelDate:  formatDate(b.NirIndividuelDate),
		ServiceAMO:         serviceAMODTO{int(b.ServiceAMO.Code), newPeriodDTO(b.ServiceAMO.Start, b.ServiceAMO.End)},
		MedecinTraitant:    b.MT,
		Couvertures:        make([]couvertureDTO, 0, len(b.Couvertures)),
	}
	if p := newPeriodDTO(b.AMO.Start, b.AMO.End); p != (periodDTO{}) {
		dto.DroitsAMO = &p
	}
	for _, c := range b.Couvertures {
		dto.Couvertures = append(dto.Couvertures, couvertureDTO{newPeriodDTO(c.Start, c.End), c.ALDCode, c.Code})
	}
	if m := b.Mutuelle; m != nil {
		dto.Mutuelle = &mutuelleDTO{
			ID:            m.ID,
			Garanties:     m.Garanties,
			Traitement:    m.Traitement,
			ServicesType:  m.ServicesType,
			Services:      m.Services,
			AiguillageSTS: string(m.AiguillageSTS),
			Periods:       make([]periodDTO, 0, len(m.Periods)),
		}
		for _, p := range m.Periods {
			dto.Mutuelle.Periods = append(dto.Mutuelle.Periods, newPeriodDTO(p.Start, p.End))
		}
	}
	if a := b.AMC; a.AMCID != "" {
		dto.AMC = &amcDTO{
			ID:            a.AMCID,
			NumEDI:        a.NumComplEDI,
			Adherent:      a.Adherent,
			Traitement:    a.TraitementAMC,
			periodDTO:     newPeriodDTO(a.Start, a.End),
			Routing:       a.Routing,
			HostID:        a.HostID,
			Domain:        a.Domain,
			AiguillageSTS: string(a.AiguillageSTS),
			ServicesType:  a.ServicesType,
			Services:      a.Services,
		}
	}
	return dto
}

func newPeriodDTO(start, end time.Time) periodDTO {
	return periodDTO{formatDate(start), formatDate(end)}
}

func formatDate(d time.Time) string {
	if d.IsZero() {
		return ""
	}
	return d.Format(time.DateOnly)
}
