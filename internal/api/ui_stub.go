package api

import (
	"fmt"
	"sync"
	"time"

	"vitaleng/internal/domain"
)

// Bouchons de l'interface : tout ce fichier remplace provisoirement l'orchestrateur.
// À supprimer au fur et à mesure du branchement (voir ui.go).
// Aucune lecture de carte, aucun appel ADRi ni API SV : données factices.

// Situation de facturation lue sur la CPS (fictive)
type Situation struct {
	Civilite   string
	Nom        string
	Specialite string
	NumFact    string
	IdNat      string
	Convention string
	Zone       string
	Indemnites string
}

// Bénéficiaire lu sur la carte Vitale (fictif)
type Beneficiaire struct {
	Nom       string
	Prenom    string
	NIR       string
	Regime    string
	Naissance string // date AM : peut être lunaire, gardée en texte
	Rang      int
	Qualite   string
	DroitsAMO string
	Mutuelle  *AMC
}

// Couverture complémentaire
type AMC struct {
	Numero      string
	Nom         string
	Contrat     string
	Debut       string
	Fin         string
	TiersPayant bool
}

// Ligne d'acte saisie
type Acte struct {
	Date      time.Time
	Saisie    string // syntaxe NGAP telle que tapée, ex. "C", "2 AMI 4,5"
	Libelle   string
	ALD       bool
	Qualif    string // qualificatif de la dépense
	Honoraire domain.Cents
}

// Facture sécurisée (historique fictif)
type Quittance struct {
	Numero     string
	Date       time.Time
	Patient    string
	Total      domain.Cents
	PartAMO    domain.Cents
	PartAMC    domain.Cents
	PartAssure domain.Cents
	Actes      []Acte
}

// Paramètres du poste
type posteConfig struct {
	Lieu     string
	Zone     string
	TPDefaut bool
}

// stubSession : une facture en cours (une seule dans la maquette)
type stubSession struct {
	mu sync.Mutex

	Situations    []Situation
	Situation     int // -1 = CPS non lue
	Beneficiaires []Beneficiaire
	Beneficiaire  int // -1 = Vitale non lue
	DroitsADRi    bool
	Anonyme       bool

	Actes      []Acte
	NumFacture int
	Securisee  bool
	Historique []Quittance
	Config     posteConfig
}

func newStubSession() *stubSession {
	return &stubSession{
		Situation:    -1,
		Beneficiaire: -1,
		NumFacture:   44,
		Config:       posteConfig{Lieu: "Cabinet", Zone: "Zone B avec ID", TPDefaut: true},
	}
}

// Fausse lecture de CPS : deux situations de facturation
func fakeCPS() []Situation {
	base := Situation{
		Civilite: "Monsieur", Nom: "TESTEUR0001 ALAIN", Specialite: "Médecine générale",
		IdNat: "899700000001", Convention: "Conventionné",
		Zone: "Zone B avec ID", Indemnites: "Indemnités kilométriques plaine",
	}
	s1, s2 := base, base
	s1.NumFact = "001000001"
	s2.NumFact = "001000002"
	s2.Zone, s2.Indemnites = "Zone A sans ID", "Indemnités kilométriques montagne"
	return []Situation{s1, s2}
}

// Fausse lecture de Vitale : une famille de trois bénéficiaires
func fakeVitale() []Beneficiaire {
	mut := &AMC{Numero: "07512345", Nom: "Mutuelle Exemple", Contrat: "Responsable",
		Debut: "01/01/2026", Fin: "31/12/2026", TiersPayant: true}
	return []Beneficiaire{
		{Nom: "MARTIN", Prenom: "PAUL", NIR: "1750375123456-78", Regime: "Régime général",
			Naissance: "12/03/1975", Rang: 1, Qualite: "Assuré", DroitsAMO: "Droits AMO ouverts", Mutuelle: mut},
		{Nom: "MARTIN", Prenom: "JULIE", NIR: "1750375123456-78", Regime: "Régime général",
			Naissance: "04/07/1978", Rang: 1, Qualite: "Conjoint", DroitsAMO: "Droits AMO ouverts", Mutuelle: mut},
		{Nom: "MARTIN", Prenom: "LÉO", NIR: "1750375123456-78", Regime: "Régime général",
			Naissance: "30/02/2012", Rang: 1, Qualite: "Enfant", DroitsAMO: "Droits AMO ouverts"},
	}
}

// Tarifs fictifs (centimes) : à remplacer par l'annexe II
var tarifs = map[string]struct {
	Prix    domain.Cents
	Libelle string
}{
	"C":   {3000, "Consultation"},
	"G":   {3000, "Consultation médecine générale"},
	"CS":  {3000, "Consultation spécialiste"},
	"APC": {6000, "Avis ponctuel de consultant"},
	"VG":  {3000, "Visite médecine générale"},
	"MD":  {1000, "Majoration de déplacement"},
	"AMI": {315, "Acte infirmier"},
	"AMK": {216, "Acte masseur-kinésithérapeute"},
	"K":   {192, "Acte de spécialité"},
	"ID":  {350, "Indemnité de déplacement"},
	"IK":  {61, "Indemnité kilométrique"},
}

// Analyse une saisie NGAP et calcule un honoraire fictif.
// La syntaxe est celle du domaine (pure) ; seul le tarif est bouchonné.
func evaluerActe(saisie string) (libelle string, honoraire domain.Cents, err error) {
	s, err := domain.ParseActSyntax(saisie)
	if err != nil {
		return "", 0, err
	}
	t, ok := tarifs[s.Code]
	if !ok {
		return "", 0, fmt.Errorf("code %q absent de la table fictive", s.Code)
	}
	if s.Fee != nil {
		return t.Libelle, *s.Fee, nil
	}
	return t.Libelle, t.Prix.MulCoef(s.Coef).Times(s.Quantity * s.Sessions), nil
}

func (s *stubSession) Total() domain.Cents {
	var t domain.Cents
	for _, a := range s.Actes {
		t += a.Honoraire
	}
	return t
}

// Contrôles fictifs avant sécurisation : à remplacer par le moteur de règles
func (s *stubSession) Bloquants() []string {
	var v []string
	if s.Situation < 0 {
		v = append(v, "Carte CPS non lue")
	}
	if s.Beneficiaire < 0 {
		v = append(v, "Carte Vitale non lue")
	}
	if len(s.Actes) == 0 {
		v = append(v, "Aucun acte saisi")
	}
	return v
}

// Fausse sécurisation : répartition AMO 70 % / AMC reste / assuré 0 en TP
func (s *stubSession) Securiser(now time.Time) Quittance {
	total := s.Total()
	amo := domain.Cents(int64(total) * 70 / 100)
	q := Quittance{
		Numero: fmt.Sprintf("%09d", s.NumFacture),
		Date:   now,
		Total:  total, PartAMO: amo,
		Actes: append([]Acte(nil), s.Actes...),
	}
	b := s.Beneficiaires[s.Beneficiaire]
	q.Patient = b.Nom + " " + b.Prenom
	if b.Mutuelle != nil && b.Mutuelle.TiersPayant {
		q.PartAMC = total - amo
	} else {
		q.PartAssure = total - amo
	}
	s.Historique = append([]Quittance{q}, s.Historique...)
	s.Securisee = true
	return q
}

// Efface la facture en cours (bouton [Eff.]) et prépare la suivante
func (s *stubSession) Effacer() {
	if s.Securisee {
		s.NumFacture++
	}
	s.Actes = nil
	s.Securisee = false
	s.Beneficiaire = -1
	s.Beneficiaires = nil
	s.DroitsADRi = false
}
