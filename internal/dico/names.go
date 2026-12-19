package dico

// Clés des dictionnaires de data/dicoSv.json : le champ
// « groupe.champ » qui porte les valeurs. Les autres champs qui partagent la
// table en sont des alias (voir Dictionary.Aliases et Key).
const (
	Application                    Name = "12.5"
	CadreRemboursement             Name = "1410.1"
	CategorieCartePS               Name = "1.8"
	CodeAccordEntentePrealable     Name = "1840.2"
	CodeAgrement                   Name = "2.17"
	CodeAiguillageSTS              Name = "107.6"
	CodeApplication                Name = "1321.7"
	CodeCivilite                   Name = "1.5"
	CodeComplementPrestation       Name = "1610.5"
	CodeConventionnel              Name = "2.13"
	CodePresentationCarnetMedical  Name = "1130.9"
	CodeDiagnosticCompatibilite    Name = "3311.3"
	CodeDeclarationMedecinTraitant Name = "104.18/1"
	CodeGestion                    Name = "101.13"
	CodeJustificationExonerationTM Name = "1820.2"
	CodeNormeEchange               Name = "1120.17"
	CodeRegime                     Name = "72.5"
	CodeRemboursementExceptionnel  Name = "2100.11"
	CodeServiceAMOBeneficiaire     Name = "104.15"
	CodeServiceAMOFamille          Name = "102.1"
	CodeSpecialite                 Name = "2.14"
	CodeZoneIK                     Name = "2.16"
	ConditionExercice              Name = "1120.12"
	ConditionnementDeconditionne   Name = "1741.5"
	DecisionAvanceFrais            Name = "1410.2"
	DisciplinePrestation           Name = "1830.2"
	EnteteSujetMessageDRE          Name = "93.7"
	EnteteSujetMessageFSE          Name = "13.7"
	FamillePS                      Name = "1120.15"
	HabilitationSignerLot          Name = "2.21"
	HabilitationSignerFacture      Name = "2.20"
	IdentifiantModuleSTS           Name = "1450.1"
	IndicateurSignature            Name = "1150.5"
	IndicateurSubstitution         Name = "1740.7"
	IndicateurTraitementAMC        Name = "109.4"
	IndicateurTraitementMutuelle   Name = "107.3"
	IndicateurMedicamentDelivre    Name = "1740.6"
	IndicateurRegimeAlsaceMoselle  Name = "1511.2"
	LieuExecution                  Name = "1610.3"
	ModePrescription               Name = "1740.12"
	ModeTraitement                 Name = "1830.3"
	ModeExercice                   Name = "2.2"
	MotifExonerationActe           Name = "3440.4"
	NatureAssurance                Name = "3230.1"
	NaturePieceJustificativeAMO    Name = "1420.1"
	NatureOperation                Name = "1110.2"
	NiveauErreur                   Name = "3520.2"
	OptionCoordination             Name = "1180.7"
	OriginePrescription            Name = "1230.1"
	QualificatifDepense            Name = "1610.7"
	Qualite                        Name = "104.14"
	RangNaissance                  Name = "104.13"
	RangLot                        Name = "16.1"
	SecteurActivite                Name = "2.4"
	SyntaxeUtilisee                Name = "13.1"
	TopCentreSante                 Name = "1120.16"
	TopCMU                         Name = "3700.1"
	TopCompatibiliteActeCCAM       Name = "3311.2"
	TopCompatibiliteDent           Name = "3301.2"
	TopDeconditionnement           Name = "1740.8"
	TopDispositifPrevention        Name = "3430.4"
	TopExonerationAutresActes      Name = "3441.2"
	TopMedecinReferent             Name = "3700.2"
	TopsAffichageModification      Name = "3790.2"
	TypeContexteFacturation        Name = "110.2"
	TypeAssociation                Name = "3321.3"
	TypeCarteLecteur               Name = "67.2"
	TypeCartePS                    Name = "1.1"
	TypeCarteVitale                Name = "101.1"
	TypeCodeCIP                    Name = "1740.2"
	TypeContrat                    Name = "1321.1"
	TypeFlux                       Name = "13.6"
	TypeServicesAssocies           Name = "107.4"
	TypeIdentificationPorteur      Name = "101.7"
	TypeIdentificationNationale    Name = "1.2"
	TypeIdentificationStructure    Name = "2.5"
	TypeEmetteurFichier            Name = "8.6"
	TypeEmetteurLot                Name = "13.2"
	TypeFonctionnelTLA             Name = "65.4"
	TypePrestation                 Name = "1730.3"
)

// Le code zone tarifaire se lit différemment selon la profession : un
// dictionnaire par famille de spécialités (PDF §4, « Code zone tarifaire »).
const (
	ZoneTarifairePrescripteur Name = "2.15/prescripteur"
	ZoneTarifaireAuxiliaire   Name = "2.15/auxiliaire"
	ZoneTarifaireDentiste     Name = "2.15/dentiste"
	ZoneTarifaireInfirmier    Name = "2.15/infirmier"
	ZoneTarifaireSageFemme    Name = "2.15/sage_femme"
	ZoneTarifaireLaboratoire  Name = "2.15/laboratoire"
	ZoneTarifaireBiologiste   Name = "2.15/biologiste"
	ZoneTarifairePharmacien   Name = "2.15/pharmacien"
)

// ZoneTarifaire renvoie le dictionnaire de zone tarifaire applicable au code
// spécialité du PS.
func ZoneTarifaire(codeSpecialite int) Name {
	switch codeSpecialite {
	case 19:
		return ZoneTarifaireDentiste
	case 21:
		return ZoneTarifaireSageFemme
	case 24:
		return ZoneTarifaireInfirmier
	case 26, 27, 28, 29:
		return ZoneTarifaireAuxiliaire
	case 30, 39, 40:
		return ZoneTarifaireLaboratoire
	case 38:
		return ZoneTarifaireBiologiste
	case 50, 51:
		return ZoneTarifairePharmacien
	default:
		return ZoneTarifairePrescripteur
	}
}

// LabelZoneTarifaire traduit une zone tarifaire selon la spécialité du PS.
func (s *Store) LabelZoneTarifaire(codeSpecialite, codeZone int) (string, bool) {
	return s.LabelInt(ZoneTarifaire(codeSpecialite), codeZone)
}
