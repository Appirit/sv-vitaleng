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

	TitleCode int    // Code_civilite : code civilité normalisé (1.5)
	Title     string // Civilite : civilité en clair
	LastName  string // Nom (1.6)
	FirstName string // Prenom (1.7)

	// Identification nationale lue sur la carte
	IdNatType  int    // type (1.2) : 0 ADELI, 8 RPPS...
	IdNatNum   string // n° (1.3), sans le type ; pour un RPPS, clé comprise
	IdNatCheck string // clé (1.4)

	// Identification de facturation
	IdFactNum   string // Numero : n° d'identification de facturation du PS (2.9)
	IdFactCheck string // Cle : clé du n° d'identification (2.10)

	// Identification de facturation du remplaçant (CPS remplaçant)
	RPNum   string // Numero_RP (2.11)
	RPCheck string // Cle_RP (2.12)

	CN    string // CN : canonical name de la CPS, IDNAT
	ADELI string // ADELI : identifiant national (RPPS, ADELI)

	SituationNum   int          // Numero_situation : n° logique de la situation de facturation (2.1)
	ModeExercice   ModeExercice // Mode_exercice (2.2)
	StatutExercice string       // statut d'exercice (2.3), table TAB-Statuts de l'ANS

	Specialite     string // Specialite : spécialité décodée
	SpecialiteCode int    // Code_specialite (2.14)

	ConventionCode ConventionCode // Code_convention (2.13)
	Convention     string         // Convention : libellé

	ZoneTarifaireCode int    // Code_zone_tarifaire (2.15)
	ZoneTarifaire     string // Zone_tarifaire : libellé
	ZoneIKCode        int    // Code_zone_IK (2.16)
	ZoneIK            string // Zone_IK : libellé

	AgrementCodes []int    // Code_agrement_n (2.17, 2.18, 2.19)
	Agrements     []string // Agrement_n : libellés des codes d'agrément
	Agrement1     string   // Agrement_1 : libellé de l'agrément 1

	CanSignFacture bool // Habilitation_Facture : habilité à signer une FSE (2.20)
	CanSignLot     bool // Habilitation_Lot : habilité à signer un lot (2.21)

	ProfessionCode string // code profession lu sur la carte (3.5), ex. 10 médecin ; vide si non lu

	ProfG15 string // Prof_G15 : profession du praticien
	SpecOrd string // Spec_Ord : code du savoir-faire

	CAS CAS // CAS : contrat d'accès aux soins (OPTAM / OPTAM-CO)

	CPS       CPSInfo       // groupe cps
	Structure StructureInfo // groupe struct

	Source PsSource
}

// Carte PS (groupe cps)
type CPSInfo struct {
	SerialNum         string         // Numero_serie : n° de série de la CPS, sans zéros à gauche ; vide si non lu
	Type              PSCardType     // Type_carte (1.1)
	Category          PSCardCategory // Cat_carte (1.8)
	In                bool           // CPS_in : CPS insérée
	PinOK             bool           // CPS_pin : CPS insérée, PIN validé
	InsertedSerialNum string         // CPS_nserie : n° de série de la CPS insérée (comparaison avec SerialNum)
}

// Structure d'exercice (groupe struct)
type StructureInfo struct {
	IdNat           string // Struct_Id_Nat : n° d'identification structure (CPS)
	SectAct         string // Struct_Sect_Act : secteur d'activité (HealthCareFacilityTypeCode)
	SecteurActivite string // Secteur_activite : code secteur d'activité (2.4), table TAB-Secteurs de l'ANS, ex. SA07
	IdentType       int    // Type_identif_structure (2.5)
	IdentNum        string // Numero_identif_structure (2.6)
	IdentCheck      string // Cle_identif_structure (2.7)
	CompanyName     string // Raison_sociale_structure (2.8)
}

// Mode d'exercice (2.2)
type ModeExercice string

const (
	ExerciceLiberal    ModeExercice = "0" // libéral, exploitant, commerçant
	ExerciceSalarie    ModeExercice = "1"
	ExerciceRemplacant ModeExercice = "4"
	ExerciceBenevole   ModeExercice = "7" // non rétribué
)

// Code conventionnel du PS (2.13)
type ConventionCode string

const (
	NonConventionne         ConventionCode = "0"
	Conventionne            ConventionCode = "1"
	ConventionneDepassement ConventionCode = "2" // dépassement permanent
	ConventionneHonLibres   ConventionCode = "3" // honoraires libres
)

// Contrat d'accès aux soins
type CAS string

const (
	CASNon    CAS = "N"
	CASOptam  CAS = "O"
	CASOptamC CAS = "C" // OPTAM-CO
)

// Type de carte PS (1.1)
type PSCardType int

const (
	CardCPS         PSCardType = 0
	CardCPF         PSCardType = 1
	CardCDE         PSCardType = 2 // CDE / CPE
	CardCDA         PSCardType = 3 // CDA / CPA
	CardLegalEntity PSCardType = 4
)

// Catégorie de carte PS (1.8)
type PSCardCategory string

const (
	CardTest PSCardCategory = "T"
	CardReal PSCardCategory = "R"
)
