package dico

// Noms des dictionnaires de data/dictionnaires.json.
const (
	Application                    Name = "application"
	CadreRemboursement             Name = "cadre_remboursement"
	CategorieCartePS               Name = "categorie_carte_ps"
	CodeAccordEntentePrealable     Name = "code_accord_entente_prealable"
	CodeAgrement                   Name = "code_agrement"
	CodeAiguillageSTS              Name = "code_aiguillage_sts"
	CodeApplication                Name = "code_application"
	CodeCivilite                   Name = "code_civilite"
	CodeComplementPrestation       Name = "code_complement_prestation"
	CodeConventionnel              Name = "code_conventionnel"
	CodePresentationCarnetMedical  Name = "code_presentation_carnet_medical"
	CodeDiagnosticCompatibilite    Name = "code_diagnostic_compatibilite"
	CodeDeclarationMedecinTraitant Name = "code_declaration_medecin_traitant"
	CodeGestion                    Name = "code_gestion"
	CodeJustificationExonerationTM Name = "code_justification_exoneration_tm"
	CodeNormeEchange               Name = "code_norme_echange"
	CodeRegime                     Name = "code_regime"
	CodeRemboursementExceptionnel  Name = "code_remboursement_exceptionnel"
	CodeServiceAMOBeneficiaire     Name = "code_service_amo_beneficiaire"
	CodeServiceAMOFamille          Name = "code_service_amo_famille"
	CodeSpecialite                 Name = "code_specialite"
	CodeZoneIK                     Name = "code_zone_ik"
	ConditionExercice              Name = "condition_exercice"
	ConditionnementDeconditionne   Name = "conditionnement_deconditionne"
	DecisionAvanceFrais            Name = "decision_avance_frais"
	DisciplinePrestation           Name = "discipline_prestation"
	EnteteSujetMessageDRE          Name = "entete_sujet_message_dre"
	EnteteSujetMessageFSE          Name = "entete_sujet_message_fse"
	FamillePS                      Name = "famille_ps"
	HabilitationSignerLot          Name = "habilitation_signer_lot"
	HabilitationSignerFacture      Name = "habilitation_signer_facture"
	IdentifiantModuleSTS           Name = "identifiant_module_sts"
	IndicateurSignature            Name = "indicateur_signature"
	IndicateurSubstitution         Name = "indicateur_substitution"
	IndicateurTraitementAMC        Name = "indicateur_traitement_amc"
	IndicateurTraitementMutuelle   Name = "indicateur_traitement_mutuelle"
	IndicateurMedicamentDelivre    Name = "indicateur_medicament_delivre"
	IndicateurRegimeAlsaceMoselle  Name = "indicateur_regime_alsace_moselle"
	LieuExecution                  Name = "lieu_execution"
	ModePrescription               Name = "mode_prescription"
	ModeTraitement                 Name = "mode_traitement"
	ModeExercice                   Name = "mode_exercice"
	MotifExonerationActe           Name = "motif_exoneration_acte"
	NatureAssurance                Name = "nature_assurance"
	NaturePieceJustificativeAMO    Name = "nature_piece_justificative_amo"
	NatureOperation                Name = "nature_operation"
	NiveauErreur                   Name = "niveau_erreur"
	OptionCoordination             Name = "option_coordination"
	OriginePrescription            Name = "origine_prescription"
	QualificatifDepense            Name = "qualificatif_depense"
	Qualite                        Name = "qualite"
	RangNaissance                  Name = "rang_naissance"
	RangLot                        Name = "rang_lot"
	SecteurActivite                Name = "secteur_activite"
	SyntaxeUtilisee                Name = "syntaxe_utilisee"
	TopCentreSante                 Name = "top_centre_sante"
	TopCMU                         Name = "top_cmu"
	TopCompatibiliteActeCCAM       Name = "top_compatibilite_acte_ccam"
	TopCompatibiliteDent           Name = "top_compatibilite_dent"
	TopDeconditionnement           Name = "top_deconditionnement"
	TopDispositifPrevention        Name = "top_dispositif_prevention"
	TopExonerationAutresActes      Name = "top_exoneration_autres_actes"
	TopMedecinReferent             Name = "top_medecin_referent"
	TopsAffichageModification      Name = "tops_affichage_modification"
	TypeContexteFacturation        Name = "type_contexte_facturation"
	TypeAssociation                Name = "type_association"
	TypeCarteLecteur               Name = "type_carte_lecteur"
	TypeCartePS                    Name = "type_carte_ps"
	TypeCarteVitale                Name = "type_carte_vitale"
	TypeCodeCIP                    Name = "type_code_cip"
	TypeContrat                    Name = "type_contrat"
	TypeFlux                       Name = "type_flux"
	TypeServicesAssocies           Name = "type_services_associes"
	TypeIdentificationPorteur      Name = "type_identification_porteur"
	TypeIdentificationNationale    Name = "type_identification_nationale"
	TypeIdentificationStructure    Name = "type_identification_structure"
	TypeEmetteurFichier            Name = "type_emetteur_fichier"
	TypeEmetteurLot                Name = "type_emetteur_lot"
	TypeFonctionnelTLA             Name = "type_fonctionnel_tla"
	TypePrestation                 Name = "type_prestation"
)

// Le code zone tarifaire se lit différemment selon la profession : un
// dictionnaire par famille de spécialités (PDF §4, « Code zone tarifaire »).
const (
	ZoneTarifairePrescripteur Name = "code_zone_tarifaire/prescripteur"
	ZoneTarifaireAuxiliaire   Name = "code_zone_tarifaire/auxiliaire"
	ZoneTarifaireDentiste     Name = "code_zone_tarifaire/dentiste"
	ZoneTarifaireInfirmier    Name = "code_zone_tarifaire/infirmier"
	ZoneTarifaireSageFemme    Name = "code_zone_tarifaire/sage_femme"
	ZoneTarifaireLaboratoire  Name = "code_zone_tarifaire/laboratoire"
	ZoneTarifaireBiologiste   Name = "code_zone_tarifaire/biologiste"
	ZoneTarifairePharmacien   Name = "code_zone_tarifaire/pharmacien"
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
