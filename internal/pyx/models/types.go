package models

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ---------------------------------------------------------------------------
// Date : date simple (typ "d"), sérialisée en ISO AAAA-MM-JJ
// ---------------------------------------------------------------------------

type Date struct{ time.Time }

// formats acceptés en lecture (ISO, Pyxvital AAAAMMJJ, saisie JJ/MM/AAAA)
var dateLayouts = []string{"2006-01-02", "20060102", "02/01/2006"}

func (d Date) MarshalJSON() ([]byte, error) {
	if d.IsZero() {
		return []byte(`""`), nil
	}
	return []byte(`"` + d.Format("2006-01-02") + `"`), nil
}

func (d *Date) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	s = strings.TrimSpace(s)
	if s == "" {
		*d = Date{}
		return nil
	}
	// on ignore une éventuelle partie horaire (AAAAMMJJ0000, ISO 8601)
	if len(s) > 10 && s[4] == '-' {
		s = s[:10]
	} else if len(s) > 8 && !strings.ContainsAny(s, "-/") {
		s = s[:8]
	}
	for _, l := range dateLayouts {
		if t, err := time.Parse(l, s); err == nil {
			d.Time = t
			return nil
		}
	}
	return fmt.Errorf("date invalide : %q", s)
}

// ---------------------------------------------------------------------------
// Cents / Coef : valeurs décimales en virgule fixe (centièmes), stockées en
// int64 pour éviter toute erreur d'arrondi flottant.
// Sérialisées en nombre JSON décimal (2650 -> 26.5).
// ---------------------------------------------------------------------------

// Cents : montant en centimes d'euro (26,50 € = 2650)
type Cents int64

// Coef : coefficient en centièmes (1,5 = 150)
type Coef int64

func (c Cents) String() string                { return formatFixed(int64(c)) }
func (c Cents) MarshalJSON() ([]byte, error)  { return []byte(formatFixed(int64(c))), nil }
func (c *Cents) UnmarshalJSON(b []byte) error { return unmarshalFixed(b, (*int64)(c)) }

func (c Coef) String() string                { return formatFixed(int64(c)) }
func (c Coef) MarshalJSON() ([]byte, error)  { return []byte(formatFixed(int64(c))), nil }
func (c *Coef) UnmarshalJSON(b []byte) error { return unmarshalFixed(b, (*int64)(c)) }

// formatFixed : 2650 -> "26.5", 2605 -> "26.05", -5 -> "-0.05", 300 -> "3"
func formatFixed(v int64) string {
	neg := v < 0
	u := uint64(v)
	if neg {
		u = -u
	}
	s := strconv.FormatUint(u/100, 10)
	if f := u % 100; f != 0 {
		s += "." + strings.TrimRight(fmt.Sprintf("%02d", f), "0")
	}
	if neg {
		s = "-" + s
	}
	return s
}

// unmarshalFixed accepte un nombre ou une chaîne ("26.5", "26,50", "-3"),
// au plus 2 décimales ; null ou "" donnent 0.
func unmarshalFixed(b []byte, dst *int64) error {
	s := strings.TrimSpace(string(bytes.Trim(b, `"`)))
	if s == "" || s == "null" {
		*dst = 0
		return nil
	}
	v, err := parseFixed(s)
	if err != nil {
		return err
	}
	*dst = v
	return nil
}

func parseFixed(s string) (int64, error) {
	orig := s
	s = strings.Replace(s, ",", ".", 1)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(strings.TrimPrefix(s, "-"), "+")
	ent, dec, _ := strings.Cut(s, ".")
	dec = strings.TrimRight(dec, "0")
	if len(dec) > 2 {
		return 0, fmt.Errorf("plus de 2 décimales : %q", orig)
	}
	if ent == "" {
		ent = "0"
	}
	dec += strings.Repeat("0", 2-len(dec))
	n, err := strconv.ParseInt(ent+dec, 10, 64)
	if err != nil || strings.ContainsAny(ent+dec, "+-") {
		return 0, fmt.Errorf("valeur décimale invalide : %q", orig)
	}
	if neg {
		n = -n
	}
	return n, nil
}

// BirthDate : date de naissance (typ "dn"), conservée en texte car les dates
// lunaires Vitale (ex. "1970-19-01") ne sont pas des dates calendaires valides.
type BirthDate string

// ---------------------------------------------------------------------------
// OuiNon : booléen tri-état (typ "ON"), zéro = non renseigné (omis en sortie)
// ---------------------------------------------------------------------------

type OuiNon uint8

const (
	ONUnset OuiNon = iota
	Oui
	Non
)

func (o OuiNon) IsZero() bool { return o == ONUnset }
func (o OuiNon) Bool() bool   { return o == Oui }

func ON(b bool) OuiNon {
	if b {
		return Oui
	}
	return Non
}

func (o OuiNon) MarshalJSON() ([]byte, error) {
	switch o {
	case Oui:
		return []byte("true"), nil
	case Non:
		return []byte("false"), nil
	}
	return []byte("null"), nil
}

// accepte true/false, "O"/"N", "1"/"0", 1/0, null
func (o *OuiNon) UnmarshalJSON(b []byte) error {
	switch strings.ToUpper(string(bytes.Trim(b, `"`))) {
	case "TRUE", "O", "OUI", "1":
		*o = Oui
	case "FALSE", "N", "NON", "0":
		*o = Non
	case "NULL", "":
		*o = ONUnset
	default:
		return fmt.Errorf("valeur O/N invalide : %s", b)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Énumérations (champs "val")
// ---------------------------------------------------------------------------

// (1610.7) Qualificatif de la dépense
type QualificatifDepense string

const (
	DepEntenteDirecte     QualificatifDepense = "D"
	DepExigenceParticul   QualificatifDepense = "E"
	DepDeplacement        QualificatifDepense = "F"
	DepActeGratuit        QualificatifDepense = "G"
	DepNonRemboursable    QualificatifDepense = "N"
	DepDepassementAutoris QualificatifDepense = "A"
	DepDepassementB       QualificatifDepense = "B"
	DepAccord             QualificatifDepense = "L"
)

// Indicateur d'actes multiples
type ActeMultiple string

const (
	ActeMultipleSans    ActeMultiple = "0"
	ActeMultipleDemi    ActeMultiple = "1" // /2
	ActeMultipleGratuit ActeMultiple = "2"
)

// Exonération particulière
type ExonerationPart string

const (
	ExoSoinsParticuliers ExonerationPart = "13"
	ExoDispositif        ExonerationPart = "17"
)

// (1840.2) Code accord entente préalable
type CodeAccordDEP string

const (
	DEPPasDeReponse CodeAccordDEP = "0"
	DEPFavorable    CodeAccordDEP = "4"
	DEPUrgence      CodeAccordDEP = "5"
	DEPNonSoumis    CodeAccordDEP = "9"
)

// Nature d'assurance
type NatureAssurance string

const (
	NatMaladie         NatureAssurance = "10"
	NatSoinsMedicaux   NatureAssurance = "22"
	NatMaternite       NatureAssurance = "30"
	NatAccidentTravail NatureAssurance = "41"
)

// Code du service AMO
type ServiceAMO string

const (
	ServAucun       ServiceAMO = "0"
	ServCMUC1       ServiceAMO = "1"
	ServCMUC2       ServiceAMO = "2"
	ServCMUC3       ServiceAMO = "3"
	ServSortantCMU  ServiceAMO = "10"
	ServACSTP       ServiceAMO = "11"
	ServACSContratA ServiceAMO = "12"
	ServACSContratB ServiceAMO = "13"
	ServACSContratC ServiceAMO = "14"
)

// Indicateur de parcours de soins
type CodePdS string

const (
	PdSExclusion             CodePdS = "01"
	PdSUrgence               CodePdS = "02"
	PdSSuisMT                CodePdS = "03"
	PdSNouveauMT             CodePdS = "04"
	PdSMTSubstitution        CodePdS = "05"
	PdSRecemmentInstalle     CodePdS = "06"
	PdSZoneSousMedicalisee   CodePdS = "07"
	PdSHorsResidence         CodePdS = "08"
	PdSAccesDirectSpecifique CodePdS = "09"
	PdSHorsAccesDirect       CodePdS = "10"
	PdSOrienteMT             CodePdS = "11"
	PdSOrienteAutreMT        CodePdS = "12"
	PdSNonRespect            CodePdS = "13"
)

// Déclaration médecin traitant
type TopMT string

const (
	TopMTOui  TopMT = "O"
	TopMTNon  TopMT = "N"
	TopMTVide TopMT = " "
)

// Nature de la pièce justificative (mode dégradé / sans Vitale)
type NaturePJ string

const (
	PJAucune          NaturePJ = "0"
	PJBulletinSalaire NaturePJ = "1"
	PJCarteAssure     NaturePJ = "2"
	PJAttestation     NaturePJ = "4"
)

// (1870.6) Condition d'exercice du prescripteur
type ConditionExercice string

const (
	CondLiberal  ConditionExercice = "L"
	CondSalarie  ConditionExercice = "S"
	CondBenevole ConditionExercice = "B"
)

// Origine de la prescription
type OriginePrescription string

const (
	OriMedecinTraitant   OriginePrescription = "T"
	OriMedecinCorrespond OriginePrescription = "O"
	OriAutreParcours     OriginePrescription = "P"
	OriHorsParcours      OriginePrescription = "S"
	OriRenouvAdapte      OriginePrescription = "A"
	OriRenouvIdentique   OriginePrescription = "I"
)

// (2.2) Mode d'exercice
type ModeExercice string

const (
	ModeLiberal    ModeExercice = "0"
	ModeSalarie    ModeExercice = "1"
	ModeRemplacant ModeExercice = "4"
	ModeBenevole   ModeExercice = "7"
)

// (2.13) Code conventionnel du PS
type CodeConvention string

const (
	ConvNon           CodeConvention = "0"
	ConvConventionne  CodeConvention = "1"
	ConvDepassement   CodeConvention = "2"
	ConvHonorairesLib CodeConvention = "3"
)

// Sexe (INSi)
type Sexe string

const (
	SexeMasculin   Sexe = "M"
	SexeFeminin    Sexe = "F"
	SexeIndetermin Sexe = "U"
)

// Mode de gestion AMC
type GestionAMC string

const (
	GestionSeparee GestionAMC = "S"
	GestionUnique  GestionAMC = "U"
)

// Code d'aiguillage STS
type AiguillageSTS string

const (
	STSFFSA  AiguillageSTS = "4"
	STSCETIP AiguillageSTS = "8"
	STSFNMF  AiguillageSTS = "M"
	STSA8    AiguillageSTS = "R"
)
