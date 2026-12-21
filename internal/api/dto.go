package api

import (
	"vitaleng/internal/domain"
	"vitaleng/internal/orchestrator"
)

// DTO JSON : contrat avec l'UI, découplé du domaine

type errorResponse struct {
	Error string `json:"error"`
	Code  string `json:"code,omitempty"` // code retour SSV, ex. 0xF001
}

type cpsResponse struct {
	Holder     holderDTO      `json:"holder"`
	Situations []situationDTO `json:"situations"`
}

// Titulaire de la carte PS, commun à toutes ses situations (groupe 1 du PDT-MR-003, FSV 1.40.34),
// complété par le code profession du groupe 3, dont les autres champs répètent le groupe 1.
// Tous les champs sont obligatoires sur la carte ; professionCode est omis si le groupe 3 n'a pas pu être lu.
type holderDTO struct {
	// Carte
	CardType     int    `json:"cardType"`            // 1.1 0 CPS, 1 CPF (en formation), 2 CDE/CPE (personnel d'établissement), 3 CDA/CPA (personnel autorisé), 4 personne morale
	CardCategory string `json:"cardCategory"`        // 1.8 T carte de test, R carte réelle
	SerialNum    string `json:"serialNum,omitempty"` // n° de série de la carte (hors groupes), sans zéros à gauche ; omis s'il n'a pas pu être lu

	// Identification nationale
	// 1.2 : 0 ADELI, 2 DRASS, 8 RPPS, 9 étudiant ;
	// suivi d'un n° d'employé : 1 cabinet ADELI, 3 FINESS, 4 SIREN, 5 SIRET, 6 cabinet RPPS
	IdNatType  int    `json:"idNatType"`
	IdNatNum   string `json:"idNatNum"`   // 1.3 n° sans le type ; pour un RPPS, les 11 chiffres, clé comprise
	IdNatCheck string `json:"idNatCheck"` // 1.4 clé du 1.3 ; pour un RPPS, répète son dernier chiffre

	// Identité
	TitleCode int    `json:"titleCode"` // 1.5 table TAB-Civil de l'ANS, ex. 13 docteur, 22 madame, 31 monsieur
	Title     string `json:"title"`     // libellé du 1.5
	LastName  string `json:"lastName"`  // 1.6
	FirstName string `json:"firstName"` // 1.7

	ProfessionCode string `json:"professionCode,omitempty"` // 3.5 table des professions de l'ANS, ex. 10 médecin
}

// Situation de facturation du PS (groupe 2 du PDT-MR-003, FSV 1.40.34, répété pour chaque situation de la carte).
// Les numéros sont ceux des champs du dictionnaire.
// Les codes numériques perdent leur zéro de tête : « 01 » sur la carte donne 1.
// Les champs omitempty sont facultatifs sur la carte.
type situationDTO struct {
	SituationNum int `json:"situationNum"` // 2.1 n° logique, à renvoyer pour choisir la situation

	// Exercice
	ModeExercice    string `json:"modeExercice,omitempty"`    // 2.2 0 libéral, 1 salarié, 4 remplaçant, 7 non rétribué
	StatutExercice  string `json:"statutExercice,omitempty"`  // 2.3 table TAB-Statuts de l'ANS
	SecteurActivite string `json:"secteurActivite,omitempty"` // 2.4 sur 4 caractères, ex. SA07 : table TAB-Secteurs de l'ANS

	// Structure d'exercice
	StructureIdType  *int   `json:"structureIdType,omitempty"`  // 2.5 0 cabinet ADELI, 1 FINESS, 2 SIREN, 3 SIRET, 4 cabinet RPPS
	StructureIdNum   string `json:"structureIdNum,omitempty"`   // 2.6
	StructureIdCheck string `json:"structureIdCheck,omitempty"` // 2.7 clé du 2.6
	CompanyName      string `json:"companyName"`                // 2.8 raison sociale

	// Identification de facturation
	IdFactNum         string `json:"idFactNum"`                   // 2.9 n° de facturation du PS, 8 chiffres
	IdFactCheck       string `json:"idFactCheck"`                 // 2.10 clé du 2.9
	RemplacantIdNum   string `json:"remplacantIdNum,omitempty"`   // 2.11 n° d'identification du PS remplaçant
	RemplacantIdCheck string `json:"remplacantIdCheck,omitempty"` // 2.12 clé du 2.11

	// Conditions de facturation : code de la carte et libellé
	ConventionCode    string `json:"conventionCode"`    // 2.13 0 non conventionné, 1 conventionné, 2 avec dépassement, 3 honoraires libres
	Convention        string `json:"convention"`        // libellé du 2.13
	SpecialiteCode    int    `json:"specialiteCode"`    // 2.14 ex. 1 médecine générale
	Specialite        string `json:"specialite"`        // libellé du 2.14
	ZoneTarifaireCode int    `json:"zoneTarifaireCode"` // 2.15 son sens dépend de la spécialité (2.14)
	ZoneTarifaire     string `json:"zoneTarifaire"`     // libellé du 2.15
	ZoneIKCode        int    `json:"zoneIKCode"`        // 2.16 0 pas d'indemnité kilométrique, 1 plaine, 2 montagne
	ZoneIK            string `json:"zoneIK"`            // libellé du 2.16

	// Agréments radio : 2.17, puis 2.18 et 2.19 (réservés à un usage futur) s'ils sont présents.
	// 0 aucun, 1 D ou DDASS, 2 A B C E F, 3 G H J, 4 K, 5 L, 6 M
	AgrementCodes []int `json:"agrementCodes"`

	// Droits de signature
	CanSignFacture bool `json:"canSignFacture"` // 2.20 peut signer une facture
	CanSignLot     bool `json:"canSignLot"`     // 2.21 peut signer un lot
}

func newCPSResponse(situations []domain.Practitioner) cpsResponse {
	resp := cpsResponse{Situations: make([]situationDTO, 0, len(situations))}
	if len(situations) > 0 {
		resp.Holder = newHolderDTO(situations[0]) // même titulaire dans toutes les situations
	}
	for _, p := range situations {
		resp.Situations = append(resp.Situations, newSituationDTO(p))
	}
	return resp
}

func newHolderDTO(p domain.Practitioner) holderDTO {
	return holderDTO{
		CardType:     int(p.CPS.Type),
		CardCategory: string(p.CPS.Category),
		SerialNum:    p.CPS.SerialNum,
		IdNatType:    p.IdNatType,
		IdNatNum:     p.IdNatNum,
		IdNatCheck:   p.IdNatCheck,
		TitleCode:    p.TitleCode,
		Title:        p.Title,
		LastName:     p.LastName,
		FirstName:    p.FirstName,

		ProfessionCode: p.ProfessionCode,
	}
}

func newSituationDTO(p domain.Practitioner) situationDTO {
	dto := situationDTO{
		SituationNum:      p.SituationNum,
		ModeExercice:      string(p.ModeExercice),
		StatutExercice:    p.StatutExercice,
		SecteurActivite:   p.Structure.SecteurActivite,
		StructureIdNum:    p.Structure.IdentNum,
		StructureIdCheck:  p.Structure.IdentCheck,
		CompanyName:       p.Structure.CompanyName,
		IdFactNum:         p.IdFactNum,
		IdFactCheck:       p.IdFactCheck,
		RemplacantIdNum:   p.RPNum,
		RemplacantIdCheck: p.RPCheck,
		ConventionCode:    string(p.ConventionCode),
		Convention:        p.Convention,
		SpecialiteCode:    p.SpecialiteCode,
		Specialite:        p.Specialite,
		ZoneTarifaireCode: p.ZoneTarifaireCode,
		ZoneTarifaire:     p.ZoneTarifaire,
		ZoneIKCode:        p.ZoneIKCode,
		ZoneIK:            p.ZoneIK,
		AgrementCodes:     append([]int{}, p.AgrementCodes...), // jamais null en JSON
		CanSignFacture:    p.CanSignFacture,
		CanSignLot:        p.CanSignLot,
	}
	// 0 est un type valide (cabinet ADELI) : c'est l'absence de numéro qui indique un type absent
	if p.Structure.IdentNum != "" {
		dto.StructureIdType = &p.Structure.IdentType
	}
	return dto
}

type vitaleSerialResponse struct {
	SerialNum string `json:"serialNum"` // sans zéros à gauche, comme card.serialNum de vitaleResponse
}

type sessionResponse struct {
	ID string `json:"id"`
}

// Cartes lues dans une session, et choix faits d'office
type cardsResponse struct {
	CPS       cpsResponse       `json:"cps"`
	Vitale    vitaleResponse    `json:"vitale"`
	Selection selectionResponse `json:"selection"`
}

// Champ absent : choix précédent conservé
type selectionRequest struct {
	Beneficiary *int `json:"beneficiary"` // rang du bénéficiaire
	Situation   *int `json:"situation"`   // situationNum (2.1), pas la position dans la liste
}

// null : pas encore choisi
type selectionResponse struct {
	Beneficiary *beneficiaryDTO `json:"beneficiary"`
	Situation   *situationDTO   `json:"situation"`
}

func newSelectionResponse(s orchestrator.Session) selectionResponse {
	var resp selectionResponse
	if s.Beneficiary != nil {
		dto := newBeneficiaryDTO(*s.Beneficiary)
		resp.Beneficiary = &dto
	}
	if s.Situation != nil {
		dto := newSituationDTO(*s.Situation)
		resp.Situation = &dto
	}
	return resp
}

type actDTO struct {
	Code      string   `json:"code"`
	Date      string   `json:"date"`
	Quantity  int      `json:"quantity"`
	CoefX100  int      `json:"coefX100"`
	Modifiers []string `json:"modifiers"`
	FeeCents  int64    `json:"feeCents"`
}

type inputRequest struct {
	Acts       []actDTO `json:"acts"`
	ThirdParty bool     `json:"thirdParty"`
}
