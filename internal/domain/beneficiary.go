package domain

import "time"

// Origine de l'identification du bénéficiaire
type IdentSource int

const (
	SourceVitaleCard IdentSource = iota // carte Vitale physique
	SourceApCV                          // application carte Vitale
	SourceAdri                          // ADRi sans carte
	SourceManual                        // saisie manuelle (mode dégradé)
)

// Bénéficiaire normalisé, calqué sur la section Pyxvital OUT/Patient/Beneficiaire.
// Données génériques en anglais, termes métier Sesam-Vitale en français.
// Les dates "d" sont des time.Time (zéro = absente). La date de naissance reste
// du texte : une date lunaire (ex. "1970-19-01") n'est pas représentable en time.Time.
type Beneficiary struct {
	PatientKey     string // Cle_patient : clé de session patient (obsolète depuis 1.64)
	PatientKeyINSC string // Cle_patient_INSC : clé de session patient

	INS       string // INS : code INS des TLSi, forme <num>-<clé>
	INSCNum   string // Numero_INSC : numéro INS calculé
	INSCCheck string // Cle_INSC : clé INS calculé

	Rang    int     // Rang : rang du bénéficiaire sur la carte (1, 2...)
	Porteur Porteur // Porteur : type d'identification du porteur (Vitale 101.7)

	LastName       string   // Nom
	FirstName      string   // Prenom
	BirthName      string   // Nom_naissance : patronyme
	BirthDate      string   // Date_de_naissance : date AM, peut être lunaire
	RangGemellaire string   // Rang_gemellaire (104.13)
	Address        []string // Adresse : destinataire, service, adresse1, adresse2, cp ville

	CodeQualite int    // Code_qualite : code qualité normalisé
	Qualite     string // Qualite : qualité en clair

	// NIR de l'ouvrant droit
	NirNum   string // Numero : numéro d'immatriculation (13 pos.)
	NirCheck string // Cle

	// NIR individuel (optionnel)
	NirIndividuelDate  time.Time // Date_individuel
	NirIndividuelNum   string    // Numero_individuel
	NirIndividuelCheck string    // Cle_individuel

	Migrant  bool // Migrant : situation de migrant
	AME      bool // AME : bénéficiaire en AME
	ALD      bool // ALD : affection longue durée
	MT       bool // MT : déclaration de médecin traitant en carte
	VitaleIn bool // Vitale_in : carte Vitale insérée

	AMO         DroitsAMO       // groupe amo
	AMC         DroitsAMC       // groupe amc
	ServiceAMO  ServiceAMO      // groupe serv
	ADRi        ADRi            // groupe adri
	Couverture  CouvertureAMO   // groupe couv : code couverture courant
	Couvertures []CouvertureAMO // groupe couvs : codes couverture présents en carte

	Source IdentSource
}

// Droits AMO (groupe amo)
type DroitsAMO struct {
	Droits bool      // Droits_AMO (donnée obsolète)
	Start  time.Time // Debut_AMO
	End    time.Time // Fin_AMO, zéro = sans fin
}

// Droits AMC (groupe amc)
type DroitsAMC struct {
	IdentifiantAMC      string        // Identifiant_AMC : n° de complémentaire B2 (109.1)
	NumComplEDI         string        // NumComplEDI : n° de complémentaire EDI (109.2)
	TraitementAMC       string        // Traitement_AMC : indicateur de traitement (109.4)
	Droits              bool          // Droits_AMC
	Gestion             GestionAMC    // Gestion
	GestionFermee       GestionAMC    // Gestion_fermee
	GarantiesEffectives string        // Garanties_effectives
	Mutuelle            string        // Mutuelle (donnée obsolète)
	CodeMutuelle        string        // Code_mutuelle (si Droits_AMC = O)
	CodeMutuelleFermee  string        // Code_mutuelle_fermee (si Droits_AMC = N)
	NomMutuelle         string        // Nom_mutuelle
	NomMutuelleFermee   string        // Nom_mutuelle_fermee
	OrganismeAMC        string        // Organisme_AMC : n° national d'AMC
	Adherent            string        // Adherent : numéro d'adhérent
	Routage             string        // Routage
	IdentifiantHote     string        // Identifiant_hote
	Domain              string        // Domaine Internet AMC
	AiguillageSTS       AiguillageSTS // Aiguillage_STS
	TypeSTS             AiguillageSTS // Type_STS
	Start               time.Time     // Periode_AMC_1
	End                 time.Time     // Periode_AMC_2, zéro = sans fin
}

// Service AMO (groupe serv)
type ServiceAMO struct {
	Code       CodeServiceAMO // Code_serviceAMO
	Start      time.Time      // Periode_serviceAMO_1
	End        time.Time      // Periode_serviceAMO_2
	SortantCMU bool           // Sortant_CMU
	ACS        bool           // ACS : type de contrat ACS
	CMU        bool           // CMU : indicateur de CMU-C
}

// Retour ADRi (groupe adri)
type ADRi struct {
	AMO      string    // ADR_AMO
	AMC      bool      // ADR_AMC
	RefDate  time.Time // ADR_DateRef (AAAAMMJJ)
	DateTime time.Time // ADR_DateTime (AAAAMMJJhhmmss)
}

// Code couverture AMO et sa période de validité (groupes couv / couvs)
type CouvertureAMO struct {
	Code  string    // Code_couverture / Codes_couverture
	Start time.Time // Periode_AMO_1 / Periodes_AMO_1
	End   time.Time // Periode_AMO_2 / Periodes_AMO_2, zéro = sans fin
}

// Type d'identification du porteur de la carte (Vitale 101.7)
type Porteur string

const (
	PorteurAssure     Porteur = "A" // NIR assuré
	PorteurAyantDroit Porteur = "B" // NIR ayant droit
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

// Code du service AMO
type CodeServiceAMO int

const (
	ServAucun       CodeServiceAMO = 0
	ServCMUC1       CodeServiceAMO = 1
	ServCMUC2       CodeServiceAMO = 2
	ServCMUC3       CodeServiceAMO = 3
	ServSortantCMU  CodeServiceAMO = 10
	ServACSTP       CodeServiceAMO = 11
	ServACSContratA CodeServiceAMO = 12
	ServACSContratB CodeServiceAMO = 13
	ServACSContratC CodeServiceAMO = 14
)
