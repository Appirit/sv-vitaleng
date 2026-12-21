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

	QualiteCode int    // Code_qualite : code qualité normalisé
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

	Vitale   VitaleInfo       // carte lue, commune à tous ses bénéficiaires
	Mutuelle *ContratMutuelle // mutuelle en carte (107, 108), nil si absente

	Source IdentSource
}

// Carte Vitale et rattachement de l'assuré (groupe 101)
type VitaleInfo struct {
	Type        VitaleCardType // 101.1
	SerialNum   string         // 101.2, sans zéros à gauche
	End         time.Time      // 101.3 : fin de validité, zéro si absente
	RegimeCode  string         // 101.10, zéro de tête compris
	Regime      string         // libellé du 101.10
	Caisse      string         // 101.11 : caisse gestionnaire
	Centre      string         // 101.12 : centre gestionnaire
	GestionCode string         // 101.13
	Gestion     string         // libellé du 101.13
}

type VitaleCardType string

const (
	VitaleReelle VitaleCardType = "R"
	VitaleTest   VitaleCardType = "T"
	VitaleDemo   VitaleCardType = "D"
)

// Mutuelle inscrite sur la carte (groupe 107) et ses périodes de droits (groupe 108)
type ContratMutuelle struct {
	ID            string // 107.1
	Garanties     string // 107.2 : garanties effectives
	Traitement    string // 107.3 : indicateur de traitement
	ServicesType  string // 107.4 : type de services associés
	Services      string // 107.5
	AiguillageSTS AiguillageSTS
	Periods       []Period
}

// Période ; borne à zéro = absente
type Period struct {
	Start, End time.Time
}

// Droits AMO (groupe amo)
type DroitsAMO struct {
	Droits bool      // Droits_AMO (donnée obsolète)
	Start  time.Time // Debut_AMO
	End    time.Time // Fin_AMO, zéro = sans fin
}

// Droits AMC (groupe amc)
type DroitsAMC struct {
	AMCID               string        // Identifiant_AMC : n° de complémentaire B2 (109.1)
	NumComplEDI         string        // NumComplEDI : n° de complémentaire EDI (109.2)
	TraitementAMC       string        // Traitement_AMC : indicateur de traitement (109.4)
	Droits              bool          // Droits_AMC
	Gestion             GestionAMC    // Gestion
	ClosedGestion       GestionAMC    // Gestion_fermee
	GarantiesEffectives string        // Garanties_effectives
	Mutuelle            string        // Mutuelle (donnée obsolète)
	MutuelleCode        string        // Code_mutuelle (si Droits_AMC = O)
	ClosedCodeMutuelle  string        // Code_mutuelle_fermee (si Droits_AMC = N)
	MutuelleName        string        // Nom_mutuelle
	ClosedMutuelleName  string        // Nom_mutuelle_fermee
	OrganismeAMC        string        // Organisme_AMC : n° national d'AMC
	Adherent            string        // Adherent : numéro d'adhérent
	Routing             string        // Routage
	HostID              string        // Identifiant_hote
	Domain              string        // Domaine Internet AMC
	AiguillageSTS       AiguillageSTS // Aiguillage_STS
	TypeSTS             AiguillageSTS // Type_STS
	ServicesType        string        // type de services associés (109.11)
	Services            string        // services associés au contrat (109.12)
	Start               time.Time     // Periode_AMC_1
	End                 time.Time     // Periode_AMC_2, zéro = sans fin
}

// Service AMO (groupe serv)
type ServiceAMO struct {
	Code       ServiceAMOCode // Code_serviceAMO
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
	Code    string    // Code_couverture / Codes_couverture
	ALDCode string    // 106.3 : 0 pas d'ALD, 1 à 3 ALD
	Start   time.Time // Periode_AMO_1 / Periodes_AMO_1
	End     time.Time // Periode_AMO_2 / Periodes_AMO_2, zéro = sans fin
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
type ServiceAMOCode int

const (
	ServNone        ServiceAMOCode = 0
	ServCMUC1       ServiceAMOCode = 1
	ServCMUC2       ServiceAMOCode = 2
	ServCMUC3       ServiceAMOCode = 3
	ServSortantCMU  ServiceAMOCode = 10
	ServACSTP       ServiceAMOCode = 11
	ServACSContratA ServiceAMOCode = 12
	ServACSContratB ServiceAMOCode = 13
	ServACSContratC ServiceAMOCode = 14
)
