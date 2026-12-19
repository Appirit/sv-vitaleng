package domain

// Origine de l'identification du praticien
type PsSource int

const (
	SourceCPS  PsSource = iota // carte CPS physique
	SourceECPS                 // e-CPS / Pro Santé Connect
)

// Praticien dans une situation de facturation donnée, calqué sur la section
// Pyxvital OUT/Praticien/PS (surcharges X comprises : CAS, CPS_in, CPS_pin, CPS_nserie).
// Données génériques en anglais, termes métier Sesam-Vitale en français.
type Practitioner struct {
	PractitionerKey string // Cle_praticien : clé de session praticien

	CodeCivilite int    // Code_civilite : code civilité normalisé (1.5)
	Civilite     string // Civilite : civilité en clair
	LastName     string // Nom
	FirstName    string // Prenom

	// Identification de facturation
	IdNum   string // Numero : n° d'identification de facturation du PS (2.9)
	IdCheck string // Cle : clé du n° d'identification (2.6)

	// Identification de facturation du remplaçant (CPS remplaçant)
	RPNum   string // Numero_RP
	RPCheck string // Cle_RP

	CN    string // CN : canonical name de la CPS, IDNAT
	ADELI string // ADELI : identifiant national (RPPS, ADELI)

	SituationNum int          // Numero_situation : n° logique de la situation de facturation
	ModeExercice ModeExercice // Mode_exercice (2.2)

	Specialite     string // Specialite : spécialité décodée
	CodeSpecialite int    // Code_specialite (2.14)

	CodeConvention CodeConvention // Code_convention (2.13)
	Convention     string         // Convention : libellé

	CodeZoneTarifaire int    // Code_zone_tarifaire (2.15)
	ZoneTarifaire     string // Zone_tarifaire : libellé
	CodeZoneIK        int    // Code_zone_IK (2.16)
	ZoneIK            string // Zone_IK : libellé

	CodesAgrement []int    // Code_agrement_n (2.17, 2.18, 2.19)
	Agrements     []string // Agrement_n : libellés des codes d'agrément
	Agrement1     string   // Agrement_1 : libellé de l'agrément 1

	HabilitationFacture bool // Habilitation_Facture : habilité à signer une FSE (2.20)
	HabilitationLot     bool // Habilitation_Lot : habilité à signer un lot (2.21)

	ProfG15 string // Prof_G15 : profession du praticien
	SpecOrd string // Spec_Ord : code du savoir-faire

	CAS CAS // CAS : contrat d'accès aux soins (OPTAM / OPTAM-CO)

	CPS       CPSInfo       // groupe cps
	Structure StructureInfo // groupe struct

	Source PsSource
}

// Carte PS (groupe cps)
type CPSInfo struct {
	SerialNum         string      // Numero_serie : n° de série de la CPS
	Type              TypeCartePS // Type_carte (1.1)
	Categorie         CatCartePS  // Cat_carte (1.8)
	In                bool        // CPS_in : CPS insérée
	PinOK             bool        // CPS_pin : CPS insérée, PIN validé
	InsertedSerialNum string      // CPS_nserie : n° de série de la CPS insérée (comparaison avec SerialNum)
}

// Structure d'exercice (groupe struct)
type StructureInfo struct {
	IdNat           string // Struct_Id_Nat : n° d'identification structure (CPS)
	SectAct         string // Struct_Sect_Act : secteur d'activité (HealthCareFacilityTypeCode)
	SecteurActivite int    // Secteur_activite : code secteur d'activité (2.4)
	TypeIdentif     int    // Type_identif_structure (2.5)
	IdentifNum      string // Numero_identif_structure (2.6)
	IdentifCheck    string // Cle_identif_structure (2.7)
	RaisonSociale   string // Raison_sociale_structure (2.8)
}

// Mode d'exercice (2.2)
type ModeExercice string

const (
	ExerciceLiberal    ModeExercice = "0" // libéral, exploitant, commerçant
	ExerciceSalarie    ModeExercice = "1"
	ExerciceRemplacant ModeExercice = "4"
	ExerciceBenevole   ModeExercice = "7"
)

// Code conventionnel du PS (2.13)
type CodeConvention string

const (
	NonConventionne         CodeConvention = "0"
	Conventionne            CodeConvention = "1"
	ConventionneDepassement CodeConvention = "2" // dépassement permanent
	ConventionneHonLibres   CodeConvention = "3" // honoraires libres
)

// Contrat d'accès aux soins
type CAS string

const (
	CASNon    CAS = "N"
	CASOptam  CAS = "O"
	CASOptamC CAS = "C" // OPTAM-CO
)

// Type de carte PS (1.1)
type TypeCartePS int

const (
	CarteCPS            TypeCartePS = 0
	CarteCPF            TypeCartePS = 1
	CarteCDE            TypeCartePS = 2 // CDE / CPE
	CarteCDA            TypeCartePS = 3 // CDA / CPA
	CartePersonneMorale TypeCartePS = 4
)

// Catégorie de carte PS (1.8)
type CatCartePS string

const (
	CarteTest   CatCartePS = "T"
	CarteReelle CatCartePS = "R"
)
