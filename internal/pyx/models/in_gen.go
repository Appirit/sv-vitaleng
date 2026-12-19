// Code généré par cmd/genmodels depuis pyxFields.json — NE PAS MODIFIER.

package models

// In : données d'entrée Pyxvital (branche IN)
type In struct {
	Actes Actes `json:"actes,omitzero"`
	CV    CV    `json:"cv,omitzero"`
	CVi   CVi   `json:"cvi,omitzero"`
	AMC   AMC   `json:"amc,omitzero"`
	PS    PS    `json:"ps,omitzero"`
	Dmp   Dmp   `json:"dmp,omitzero"`
}

// ===== Groupe Actes =====

type Actes struct {
	// Section « PRESTATION »
	Prestations []ActesPrestation `json:"acts,omitzero"`
	// Section « FACTURE »
	Facture ActesFacture `json:"fac,omitzero"`
	// Section « ASSURANCE »
	Assurance ActesAssurance `json:"trt,omitzero"`
	// Section « Médecin Traitant / Parcours de soins »
	MT ActesMT `json:"pds,omitzero"`
	// Section « REMBOURSEMENT »
	Remboursement ActesRemboursement `json:"rmb,omitzero"`
	// Section « IRIS »
	IRIS ActesIRIS `json:"iris,omitzero"`
	// Section « AMO »
	AMO ActesAMO `json:"amo,omitzero"`
	// Section « AMC »
	AMC ActesAMC `json:"amc,omitzero"`
	// Section « PRESCRIPTION » (hors spécialités de prescripteurs)
	Prescription ActesPrescription `json:"prescr,omitzero"`
	// Section « PS_SOUS_TRAITANT » (ou Exécutant)
	PSSousTraitants []ActesPSSousTraitant `json:"exec,omitzero"`
	// Section « PS »
	Forcage map[string]string `json:"forcages,omitzero"`
}

// ActesPrestation : Section « PRESTATION »
type ActesPrestation struct {
	// (1610.2) Date d'exécution
	Date Date `json:"date,omitzero"`
	// (1610.3) Lieu d'exécution
	Domicile OuiNon `json:"dom,omitzero"`
	// (1610.6) Montant des honoraires (dépassement compris)
	MontantHonoraires Cents `json:"mtHon,omitzero"`
	// (1610.7) Qualificatif de la dépense
	QualificatifDepense QualificatifDepense `json:"dep,omitzero"`
	// (1610.9) Quantité
	Quantite int `json:"qte,omitzero"`
	// (1610.4) Code prestation (suivant nomenclature officielle NAGP) ou bien indicateur 'CCAM' pour spécifier un acte CCAM défini par des champs supplémentaires
	Code string `json:"cod,omitzero"`
	// (1610.8) Coefficient
	Coefficient Coef `json:"coef,omitzero"`
	// Indicateur d'actes multiples
	ActeMultiple ActeMultiple `json:"div2,omitzero"`
	// (1610.10) Dénombrement, nombre de séances
	Denombrement int `json:"denR,omitzero"`
	// (1610.11 1730.9) Prix unitaire public
	ValeurLpp Cents `json:"pu,omitzero"`
	// Code LPP ou NBAM
	CodeAffine string `json:"affine,omitzero"`
	// (2100.2) Code de l'acte CCAM
	CodeCCAM string `json:"ccam,omitzero"`
	// Complément Activité/phase au code CCAM
	CodeComplCCAM string `json:"actPha,omitzero"`
	// (2100.6) Code modificateurs au code CCAM (4 simultanément au maximum)
	ModificateursCCAM string `json:"mod,omitzero"`
	// Code supplémentaire optionnel au code CCAM sur 3 caractères, en plus des modificateurs : association non prévue/remboursement exceptionnel/supplément de charge
	CodeSupplCCAM string `json:"ccamSuppl,omitzero"`
	// Indicateur pour les actes effectués la nuit (NGAP)
	Nuit OuiNon `json:"nuit,omitzero"`
	// Indicateur pour actes effectués en urgence
	Urgence OuiNon `json:"urg,omitzero"`
	// Indicateur pour les actes effectués le dimanche ou un jour férié (NGAP)
	DJF OuiNon `json:"ferie,omitzero"`
	// Exonération particulière
	Exoneration ExonerationPart `json:"exoUser,omitzero"`
	// Affection Longue Durée
	ALD OuiNon `json:"ald,omitzero"`
	// Numéros normalisés de dents pour les soins dentaires (dentistes uniquement)
	NumeroDents []int `json:"dents,omitzero"`
	// Demande d'Entente Préalable
	DEP OuiNon `json:"ap,omitzero"`
	// (1840.2) Code accord entente préalable
	CodeAccordDEP CodeAccordDEP `json:"accord,omitzero"`
	// Date de postage de la demande
	DateDEP Date `json:"apDate,omitzero"`
	// En mode dégradé ou Sesam sans vitale : Spécifie une exonération quand le code couverture est à 0
	MentionParticuliere string `json:"exonPart,omitzero"`
}

// ActesFacture : Section « FACTURE »
type ActesFacture struct {
	// Date de facture, actif uniquement en mode TLA PdT
	Date Date `json:"date,omitzero"`
	// Numéro de la Facture à créer. NB : l'utilisation de ce champ est conditionnée à l'inscription dans le profil du module de cette option (contacter Pyxistem à cet effet)
	Numero string `json:"factNum,omitzero"`
	// Clé de session patient NB : cette notion est dorénavant obsolète (version 1.64 ou supérieure)
	ClePatient string `json:"idPat,omitzero"`
	// Clé de session patient
	ClePatientINSC string `json:"idInsc,omitzero"`
	// Clé de session praticien
	ClePraticien string `json:"psKey,omitzero"`
}

// ActesAssurance : Section « ASSURANCE »
type ActesAssurance struct {
	// Code de nature d'assurance
	Nature NatureAssurance `json:"natAuto,omitzero"`
	// Accident de droit commun
	Accident OuiNon `json:"adc,omitzero"`
	// Date de l'accident de droit commun, en assurance maladie, si « Accident » est sélectionné dans le groupe Prestation Pour les natures maternité et accident du travail respectivement, la date correspond à : - date d'accouchement effective ou à défaut date présumée de début de grossesse, - date de l'Accident du Travail.
	Date Date `json:"adcDate,omitzero"`
	// Permet de forcer la date de fin théorique de maternité
	DateFinMater Date `json:"finMater,omitzero"`
	// Indicateur de forçage ALD en carte
	ForcageAld OuiNon `json:"aldAttest,omitzero"`
	// Code du Service AMO par attestation
	ForcageServiceAMO ServiceAMO `json:"servAttest,omitzero"`
	// En cas d'AT et lu sur le feuillet AT, organisme prenant en charge l'AT NB : la présence de ce champ signifie également et implicitement la présence du feuillet AT
	Organisme string `json:"atOrg,omitzero"`
	// Numéro d'AT éventuel (régime général)
	Numero string `json:"atNum,omitzero"`
	// Clé du numéro d'AT
	Cle string `json:"atCle,omitzero"`
	// Permet de positionner une nature d'assurance lorsque le code couverture en impose une autre.
	NatureDirect NatureAssurance `json:"natUser,omitzero"`
}

// ActesMT : Section « Médecin Traitant / Parcours de soins »
type ActesMT struct {
	// Indicateur de contexte de parcours de soins (Alternative possible avec le champ PdS)
	CodePdS CodePdS `json:"ips,omitzero"`
	// Indicateur de contexte de parcours de soins (Alternative numérique possible avec champ Code_PdS)
	PdS string `json:"ipsText,omitzero"`
	// Déclaration médecin traitant (optionnel - indication du PS)
	TopMT TopMT `json:"topMt,omitzero"`
	// Nom médecin ayant orienté le patient
	Nom string `json:"nom,omitzero"`
	// Prénom médecin ayant orienté le patient
	Prenom string `json:"prenom,omitzero"`
}

// ActesRemboursement : Section « REMBOURSEMENT »
type ActesRemboursement struct {
	// Même signification que TP_AMO, mais la valeur spécifiée ici est toujours retenue, quelque soient les automatismes de Pyxvital
	TPAMODirect OuiNon `json:"tpAmoUser,omitzero"`
	// Indicateur de sélection du Tiers Payant pour l'AMO
	TPAMO OuiNon `json:"tpAmoAuto,omitzero"`
	// Tiers_payant_partie_obligatoire : alias de TP_AMO (même tag "tpAmoAuto")
	// Indicateur d'actes en série (utile notamment pour spécifier un acte isolé faisant partie d'une série)
	ActesSerie OuiNon `json:"acteSerie,omitzero"`
	// Indicateur spécifiant le cas du TP intégral de la SNCF (spécialité PS médecin uniquement - patient SNCF). Permet également dans le cas d'un PS prescrit et d'un patient de code situation 0401 de répondre à la question « Prescription établie par médecin SNCF ? »
	MedecinSNCF OuiNon `json:"medSncf,omitzero"`
	// Déclenche la situation de victime d'attentat pour un bénéficiaire quelle que soit sa nature d'assurance
	VictimesAttentat OuiNon `json:"victAtt,omitzero"`
	// Indicateur de facturation AMC
	AMC OuiNon `json:"amcAuto,omitzero"`
	// Même signification que AMC, mais la valeur spécifiée ici est toujours retenue, quelque soient les automatismes de Pyxvital
	AMCDirect OuiNon `json:"amcUser,omitzero"`
	// Indicateur de sélection du Tiers Payant pour l'AMC
	TPAMC OuiNon `json:"tpAmcAuto,omitzero"`
	// Tiers_payant_partie_complementaire : alias de TP_AMC (même tag "tpAmcAuto")
	// Même signification que TP_AMC, mais la valeur spécifiée ici est toujours retenue, quelque soient les automatismes de Pyxvital
	TPAMCDirect OuiNon `json:"tpAmcUser,omitzero"`
	// En mode masqué répond aux questions relatives à la CMU en gestion séparée. 'Préférez-vous réaliser une FSE en gestion unique' Si « OUI » TP_coord=O Si « NON » TP_coord=N Si TP_coord=N la réponse à la question 'Une attestation AMO a-t-elle été produite pour justifier de la CMU' est Oui. Pour répondre non à cette question il faut positionner CMU=N dans la section [Remboursement].
	TpCoord OuiNon `json:"tpCoord,omitzero"`
}

// ActesIRIS : Section « IRIS »
type ActesIRIS struct {
	// Pièce justificative en mode dégradé ou SESAM sans Vitale
	NaturePieceJustificative NaturePJ `json:"pjNat,omitzero"`
	// Date de la pièce
	Date Date `json:"pjDate,omitzero"`
	// Code origine de la pièce
	Origine string `json:"pjOrigine,omitzero"`
}

// ActesAMO : Section « AMO »
type ActesAMO struct {
	// Montant de la Prise en Charge (SMG)
	MontantPec Cents `json:"pecMt,omitzero"`
}

// ActesAMC : Section « AMC »
type ActesAMC struct {
	// Numéro de formule AMC pour l'acte n° n, et paramètres éventuels associés
	Formules []string `json:"formules,omitzero"`
	// Montant AMC spécifié directement acte / acte
	MontantRemboursables []Cents `json:"mtRem,omitzero"`
	// Montant AMC spécifié directement globalement pour la facture
	TotalMontantRemboursable Cents `json:"totMtRemb,omitzero"`
	// Reference de Prise en charge
	Pec string `json:"pecRef,omitzero"`
	// Date de référence AMC
	Date Date `json:"date,omitzero"`
	// Forcer la date de fin AMC
	Date2 Date `json:"fin,omitzero"`
}

// ActesPrescription : Section « PRESCRIPTION » (hors spécialités de prescripteurs)
type ActesPrescription struct {
	// Date de prescription
	Date Date `json:"prescrDate,omitzero"`
	// Numéro d'identification prescripteur
	Numero string `json:"idNum,omitzero"`
	// Clé du numéro d'identification prescripteur
	Cle string `json:"idCle,omitzero"`
	// (1870.6) Condition d'exercice
	ConditionExercice ConditionExercice `json:"condExercice,omitzero"`
	// Numéro de spécialité prescripteur
	CodeSpecialite int `json:"spe,omitzero"`
	// Numéro RPPS du prescripteur
	NumeroRPPS string `json:"rppsNum,omitzero"`
	// Clé du numéro RPPS
	CleRPPS string `json:"rppsCle,omitzero"`
	// Identifiant de la structure à laquelle appartient le prescripteur
	Structure string `json:"numStruct,omitzero"`
	// Origine de la prescription (optionnel)
	Origine OriginePrescription `json:"prescrOri,omitzero"`
}

// ActesPSSousTraitant : Section « PS_SOUS_TRAITANT » (ou Exécutant)
type ActesPSSousTraitant struct {
	// Numéro d'identification exécutant
	Numero string `json:"idNum,omitzero"`
	// Clé du numéro d'identification exécutant
	Cle string `json:"idCle,omitzero"`
	// Numéro de spécialité exécutant
	CodeSpecialite int `json:"spe,omitzero"`
	// Code de zone tarifaire
	CodeZoneTarifaire int `json:"zisd,omitzero"`
	// Mode d'exercice (2.2)
	ModeExercice ModeExercice `json:"modeExercice,omitzero"`
	// Code conventionnel du PS (CPS 2.13)
	CodeConvention CodeConvention `json:"conv,omitzero"`
	// Numéro RPPS de l'exécutant
	NumeroRPPS string `json:"rppsNum,omitzero"`
	// Clé du numéro RPPS
	CleRPPS string `json:"rppsCle,omitzero"`
	// Identifiant de la structure à laquelle appartient l'exécutant
	Structure string `json:"numStruct,omitzero"`
}

// ===== Groupe CV =====

type CV struct {
	// Section « BENEFICIAIRE »
	Beneficiaire CVBeneficiaire `json:"ben,omitzero"`
	// Section « ASSURE »
	Assure CVAssure `json:"ass,omitzero"`
	// Section « MEDICO_ADMINISTRATIF »
	MedicoAdministratif CVMedicoAdministratif `json:"adm,omitzero"`
	// Section « ASSURANCE »
	Assurance CVAssurance `json:"trt,omitzero"`
}

// CVBeneficiaire : Section « BENEFICIAIRE »
type CVBeneficiaire struct {
	// Nom du bénéficiaire
	Nom string `json:"nom,omitzero"`
	// Prénom du bénéficiaire
	Prenom string `json:"prenom,omitzero"`
	// Date de naissance du bénéficiaire
	DateDeNaissance BirthDate `json:"dateNais,omitzero"`
	// Rang de naissance (104.13)
	RangGemellaire string `json:"rangNais,omitzero"`
	// Code qualité normalisé du bénéficiaire
	CodeQualite int `json:"qualCode,omitzero"`
	// Qualité du bénéficiaire
	Qualite string `json:"qualText,omitzero"`
	// Numéro d'immatriculation individuel (optionnel)
	NumeroIndividuel string `json:"nirIndividu,omitzero"`
	// Clé du numéro d'immatriculation individuel (optionnel)
	CleIndividuel string `json:"nirIndividuCle,omitzero"`
	// Code couverture si restitué d'une lecture de carte Vitale, ou d'un bon d'examen
	CodeCouverture string `json:"couv,omitzero"`
}

// CVAssure : Section « ASSURE »
type CVAssure struct {
	// Rang de l’assuré sur la carte (1,2...)
	Rang int `json:"rang,omitzero"`
	// Nom de l'assuré
	Nom string `json:"nom,omitzero"`
	// Prénom de l'assuré
	Prenom string `json:"prenom,omitzero"`
	// Numéro d'immatriculation (13 pos.)
	Numero string `json:"nirOdNum,omitzero"`
	// Clé du numéro d'immatriculation
	Cle string `json:"nirOdCle,omitzero"`
	// Date de naissance de l'assuré
	DateDeNaissance BirthDate `json:"dateNais,omitzero"`
	// Rang de naissance (104.13)
	RangGemellaire string `json:"rangNais,omitzero"`
}

// CVMedicoAdministratif : Section « MEDICO_ADMINISTRATIF »
type CVMedicoAdministratif struct {
	// Code du régime d'assurance maladie (101.10)
	CodeRegime string `json:"amoreg,omitzero"`
	// Numéro de caisse gestionnaire (101.11)
	CaisseGestionnaire string `json:"amocais,omitzero"`
	// Numéro du centre gestionnaire (101.12)
	CentreGestionnaire string `json:"amocen,omitzero"`
	// Code de gestion (101.13)
	CodeGestion string `json:"gestion,omitzero"`
}

// CVAssurance : Section « ASSURANCE »
type CVAssurance struct {
	// Code de nature d'assurance
	Nature NatureAssurance `json:"natAuto,omitzero"`
	// Flag positionnant ou non la nature « Alsace-Moselle »
	AlsaceMoselle OuiNon `json:"alsMos,omitzero"`
}

// ===== Groupe CVi =====

type CVi struct {
	// Téléservice INSi : Identité Nationale de Santé
	Individu CViIndividu `json:"ben,omitzero"`
}

// CViIndividu : Téléservice INSi : Identité Nationale de Santé
type CViIndividu struct {
	// Nom du bénéficiaire
	Nom string `json:"nom,omitzero"`
	// Prénoms, liste possible - séparateurs + , ;
	Prenom string `json:"prenom,omitzero"`
	// Date de naissance du bénéficiaire
	DateDeNaissance BirthDate `json:"dateNais,omitzero"`
	// Code Officiel Géographique (COG) de l'INSEE
	LieuDeNaissance string `json:"codeGeoNais,omitzero"`
	// Sexe
	Sexe Sexe `json:"sexe,omitzero"`
}

// ===== Groupe AMC =====

type AMC struct {
	// Section « AMC »
	AMC AMCAMC `json:"amc,omitzero"`
}

// AMCAMC : Section « AMC »
type AMCAMC struct {
	// Mode de gestion
	Gestion GestionAMC `json:"gs,omitzero"`
	// Présentation ou non d'une attestation papier
	Attestation OuiNon `json:"attest,omitzero"`
	// Type de convention
	TypeConvention string `json:"typConv,omitzero"`
	// Critère secondaire en table des conventions
	CritereSecondaire string `json:"cs,omitzero"`
	// Numéro de mutuelle (En gestion unique)
	Mutuelle string `json:"mutNum,omitzero"`
	// Numéro d'organisme AMC (gestion séparée)
	Organisme string `json:"orgNum,omitzero"`
	// Numéro d'adhérent AMC (1321.3)
	Adherent string `json:"adh,omitzero"`
	// Identifiant de l'assuré AMC (1321.12)
	Idassure string `json:"idAss,omitzero"`
	// Référence de prise en charge AMC (le cas échéant)
	PEC string `json:"pecRef,omitzero"`
	// Indicateur de traitement (voir codes dans tables IndicMUT.tab ou IndicAMC.tab suivant mode de gestion)
	Traitement string `json:"it,omitzero"`
	// Code d'aiguillage STS
	AiguillageSTS AiguillageSTS `json:"aig,omitzero"`
	// Code de routage
	Routage string `json:"route,omitzero"`
	// Identifiant de l'hôte
	Hote string `json:"hote,omitzero"`
	// Domaine Internet
	Domaine string `json:"domaine,omitzero"`
	// Date d'ouverture des droits AMC
	Date1 Date `json:"start,omitzero"`
	// Date de fin des droits AMC
	Date2 Date `json:"end,omitzero"`
}

// ===== Groupe PS =====

type PS struct {
	// Section « PS »
	PS PSPS `json:"ps,omitzero"`
}

// PSPS : Section « PS »
type PSPS struct {
	// Nom du praticien
	Nom string `json:"nom,omitzero"`
	// Prénom du praticien
	Prenom string `json:"prenom,omitzero"`
	// Numéro de facturation
	Numero string `json:"idNum,omitzero"`
	// Clé du n° de facturation
	Cle string `json:"idCle,omitzero"`
	// N° ADELI avec clé (optionnel), ou plus généralement Identifiant national, dont RPPS avec type et clé
	ADELI string `json:"idnat,omitzero"`
	// Mode d'exercice (2.2)
	ModeExercice ModeExercice `json:"modeExercice,omitzero"`
	// Code conventionnel du PS (CPS 2.13)
	CodeConvention CodeConvention `json:"conv,omitzero"`
	// Code de spécialité PS
	CodeSpecialite int `json:"spe,omitzero"`
	// Code de zone tarifaire
	CodeZoneTarifaire int `json:"zisd,omitzero"`
	// Code de zone IK
	CodeZoneIK int `json:"zoneIk,omitzero"`
	// Code d'agrément
	CodeAgrements []string `json:"agr,omitzero"`
	// Numéro de caisse PS (optionnel - utile uniquement pour initialiser le paramétrage correspondant)
	Caisse string `json:"amoAffil,omitzero"`
}

// ===== Groupe dmp =====

type Dmp struct {
	// Section « Message »
	Msg DmpMsg `json:"msg,omitzero"`
	// Section « PS »
	PS DmpPS `json:"ps,omitzero"`
	// Données du support Vitale puis de l'identification DMP
	Support DmpSupport `json:"support,omitzero"`
	// Données générale du message
	Ses DmpSes `json:"ses,omitzero"`
	// Section « lps »
	LPS DmpLPS `json:"lps,omitzero"`
	// Section « search »
	Search DmpSearch `json:"search,omitzero"`
	// Section « rech »
	Rech DmpRech `json:"rech,omitzero"`
	// Section « Patient »
	Pat DmpPat `json:"pat,omitzero"`
	// Section « Repr. légal »
	Lgl DmpLgl `json:"lgl,omitzero"`
	// Section « doc_n »
	Docs []DmpDoc `json:"doc_n,omitzero"`
	// Section « Auteur du document»
	Author DmpAuthor `json:"author,omitzero"`
	// Section « Propriétaire »
	Custodian DmpCustodian `json:"custodian,omitzero"`
	// Section « Signataire »
	Authenticator DmpAuthenticator `json:"authenticator,omitzero"`
	// Section « soin »
	Soin DmpSoin `json:"soin,omitzero"`
	// Section « lot »
	Lot DmpLot `json:"lot,omitzero"`
	// Section « sign »
	Sign DmpSign `json:"sign,omitzero"`
	// Section « find »
	Find DmpFind `json:"find,omitzero"`
}

// DmpMsg : Section « Message »
type DmpMsg struct {
	// suffixe d'URL relative par rapport au nom de domaine du serveur
	To string `json:"to,omitzero"`
	// balise <Action> de l'enveloppe
	Urn string `json:"urn,omitzero"`
	// 2020-11-19T09:40:15Z
	HorodatageUtcIso string `json:"horodatageUtcIso,omitzero"`
	// TD02, TD05, TD13a, TD13b
	IdRequest string `json:"idRequest,omitzero"`
	// 20201119094015
	HorodatageUtc14 string `json:"horodatageUtc14,omitzero"`
	// Identifiant de la requête dans le LPS
	UniqueId string `json:"uniqueId,omitzero"`
	// 20201111094015
	Horodatage14 string `json:"horodatage14,omitzero"`
}

// DmpPS : Section « PS »
type DmpPS struct {
	// code de la catégorie professionnelle
	CategProfCode string `json:"categProfCode,omitzero"`
	// catégorie professionnelle
	CategProfName string `json:"categProfName,omitzero"`
	// OID de la catégorie professionnelle
	CategProfOid string `json:"categProfOid,omitzero"`
	// canonical name de la CPS, IDNAT
	CN string `json:"cn,omitzero"`
	// Nom
	Nom string `json:"nom,omitzero"`
	// code établissement
	OrganizationCode string `json:"organizationCode,omitzero"`
	// Nom du cabinet
	OrganizationName string `json:"organizationName,omitzero"`
	// Prénom
	Prenom string `json:"prenom,omitzero"`
	// Code du savoir faire
	SavoirFaireCode string `json:"savoirFaireCode,omitzero"`
	// Savoir faire
	SavoirFaireName string `json:"savoirFaireName,omitzero"`
	// OID du Savoir faire
	SavoirFaireOid string `json:"savoirFaireOid,omitzero"`
	// Code du Secteur d'activité
	SectActivCode string `json:"sectActivCode,omitzero"`
	// Secteur d'activité
	SectActivName string `json:"sectActivName,omitzero"`
	// OID du Secteur d'activité
	SectActivOid string `json:"sectActivOid,omitzero"`
	// C=FR,title=Médecin,CN=899700246798...
	SubjectName string `json:"subjectName,omitzero"`
}

// DmpSupport : Données du support Vitale puis de l'identification DMP
type DmpSupport struct {
	// Date de naissance du patient
	BirthDateIso string `json:"birthDateIso,omitzero"`
	// NIR certifié et Clé
	InsDmp string `json:"insDmp,omitzero"`
	// ID complet de l'INS
	InsDmpId string `json:"insDmpId,omitzero"`
	// OID qualifiant l'INS
	InsDmpOid string `json:"insDmpOid,omitzero"`
	// TD00
	NirIndividuId string `json:"nirIndividuId,omitzero"`
	// TD00
	NirOdId string `json:"nirOdId,omitzero"`
	// Rang gémellaire du bénéficiaire
	RangNaissance string `json:"rangNaissance,omitzero"`
}

// DmpSes : Données générale du message
type DmpSes struct {
	// Mode d'accès demandé par l'utilisateur
	AccesCode string `json:"accesCode,omitzero"`
	// calculé avant appel
	AccesName string `json:"accesName,omitzero"`
	// ODI de l'accès
	AccesOid string `json:"accesOid,omitzero"`
	// Raison du mode d'accès demandé
	AccesRaison string `json:"accesRaison,omitzero"`
	// AJOUT | MODIFICATION | SUPPRESSION
	Autorisation string `json:"autorisation,omitzero"`
	// le PS demande la connexion secrète au DMP
	ConnexionSecrete string `json:"connexionSecrete,omitzero"`
	// Rôle spécifique éventuel
	RoleMt string `json:"roleMt,omitzero"`
}

// DmpLPS : Section « lps »
type DmpLPS struct {
	// Id unique de la version client
	ID string `json:"id,omitzero"`
	// Nom d'homologation
	Name string `json:"name,omitzero"`
	// Num homolog.
	Num string `json:"num,omitzero"`
	// Version Pyxvital d'homologation
	Version string `json:"version,omitzero"`
}

// DmpSearch : Section « search »
type DmpSearch struct {
	// TD04
	DateType string `json:"dateType,omitzero"`
	// TD04
	StartDate string `json:"startDate,omitzero"`
}

// DmpRech : Section « rech »
type DmpRech struct {
	// TD05
	Commune string `json:"commune,omitzero"`
	// TD05
	CP string `json:"cp,omitzero"`
	// TD05
	DateNaissance string `json:"dateNaissance,omitzero"`
	// TD05
	NomUsuel string `json:"nomUsuel,omitzero"`
	// TD05
	Prenom string `json:"prenom,omitzero"`
	// TD05
	Sexe string `json:"sexe,omitzero"`
	// TD05
	UseA string `json:"useA,omitzero"`
	// TD05
	UseN string `json:"useN,omitzero"`
}

// DmpPat : Section « Patient »
type DmpPat struct {
	// rue
	Adr1 string `json:"adr1,omitzero"`
	// complément
	Adr2 string `json:"adr2,omitzero"`
	// Date de naissance
	BirthDate8 string `json:"birthDate8,omitzero"`
	// TD13b, TD21-ClinicalDocument
	Civilite string `json:"civilite,omitzero"`
	// Commune
	Commune string `json:"commune,omitzero"`
	// Code postal
	CP string `json:"cp,omitzero"`
	// adresse mail
	Mail string `json:"mail,omitzero"`
	// Nom
	Nom string `json:"nom,omitzero"`
	// calculé
	OppositionAccesUrgenceX string `json:"oppositionAccesUrgenceX,omitzero"`
	// calculé
	OppositionBrisGlaceX string `json:"oppositionBrisGlaceX,omitzero"`
	// Patronyme
	Patronyme string `json:"patronyme,omitzero"`
	// Pays
	Pays string `json:"pays,omitzero"`
	// Pays de naissance
	PaysNais string `json:"paysNais,omitzero"`
	// Mobile
	Portable string `json:"portable,omitzero"`
	// Prénom
	Prenom string `json:"prenom,omitzero"`
	// Sexe
	Sexe string `json:"sexe,omitzero"`
	// Tél.
	Tel string `json:"tel,omitzero"`
}

// DmpLgl : Section « Repr. légal »
type DmpLgl struct {
	// TD13b
	Adr1 string `json:"Adr1,omitzero"`
	// TD13b
	Adr2 string `json:"Adr2,omitzero"`
	// TD13b
	Civilite string `json:"civilite,omitzero"`
	// TD13b
	CodeParente string `json:"codeParente,omitzero"`
	// TD13b
	Commune string `json:"Commune,omitzero"`
	// TD13b
	Cp string `json:"Cp,omitzero"`
	// TD13b
	Mail string `json:"mail,omitzero"`
	// TD13b
	Nom string `json:"nom,omitzero"`
	// TD13b
	Patronyme string `json:"patronyme,omitzero"`
	// TD13b
	Pays string `json:"Pays,omitzero"`
	// TD13b
	Portable string `json:"portable,omitzero"`
	// TD13b
	Prenom string `json:"prenom,omitzero"`
	// TD13b
	Tel string `json:"tel,omitzero"`
}

// DmpDoc : Section « doc_n »
type DmpDoc struct {
	// TD33a, TD33b
	AuthorInstitutionComp string `json:"authorInstitutionComp,omitzero"`
	// TD33a, TD33b
	AuthorPersonComp string `json:"authorPersonComp,omitzero"`
	// TD33a, TD33b
	AuthorRole string `json:"authorRole,omitzero"`
	// TD33a, TD33b
	AuthorSpecialtyComp string `json:"authorSpecialtyComp,omitzero"`
	// TD33c, TD33d
	AuthorUuidA string `json:"authorUuidA,omitzero"`
	// TD33a, TD33b
	AuthorUuidB string `json:"authorUuidB,omitzero"`
	// TD21-lot-multipart
	Cda string `json:"cda,omitzero"`
	// TD21-js
	Cda64 string `json:"cda64,omitzero"`
	// TD21-js, TD21-lot-multipart
	CdaFilename string `json:"cdaFilename,omitzero"`
	// TD21-js, TD33a, TD33b
	ClassificationTypeCode string `json:"classificationTypeCode,omitzero"`
	// TD21-js, TD33a, TD33b
	ClassificationTypeOid string `json:"classificationTypeOid,omitzero"`
	// TD21-js, TD33a, TD33b
	ClassificationTypeText string `json:"classificationTypeText,omitzero"`
	// TD33a, TD33b
	ClassificationTypeUuid string `json:"classificationTypeUuid,omitzero"`
	// TD33a, TD33b
	ConfidentialityCode string `json:"confidentialityCode,omitzero"`
	// TD33a, TD33b
	ConfidentialityOid string `json:"confidentialityOid,omitzero"`
	// TD21-js
	ConfidentialityPat string `json:"confidentialityPat,omitzero"`
	// TD21-js
	ConfidentialityPS string `json:"confidentialityPS,omitzero"`
	// TD21-js
	ConfidentialityRL string `json:"confidentialityRL,omitzero"`
	// TD33a, TD33b
	ConfidentialityText string `json:"confidentialityText,omitzero"`
	// TD33a, TD33b
	ConfidentialityUuid string `json:"confidentialityUuid,omitzero"`
	// TD21-ClinicalDocument
	Content64 string `json:"content64,omitzero"`
	// TD21-ClinicalDocument
	ContentType string `json:"contentType,omitzero"`
	// TD21-ClinicalDocument, TD21-js, TD33a, TD33b
	CreationTime19 string `json:"creationTime19,omitzero"`
	// TD21-js
	CreationTimeUtc14 string `json:"creationTimeUtc14,omitzero"`
	// TD21-js, TD33a, TD33b
	Description string `json:"description,omitzero"`
	// TD21-js, TD33a, TD33b
	DocId string `json:"docId,omitzero"`
	// TD33a, TD33b, TD33c, TD33d
	DocLid string `json:"docLid,omitzero"`
	// TD21-ClinicalDocument, TD21-js, TD32, TD33a, TD33b, TD90b
	DocOid string `json:"docOid,omitzero"`
	// TD21-js, TD31d, TD31g, TD33a, TD33b
	DocUuid string `json:"docUuid,omitzero"`
	// TD21-js, TD33a, TD33b
	EventCode string `json:"eventCode,omitzero"`
	// TD21-js, TD33a, TD33b
	EventOid string `json:"eventOid,omitzero"`
	// TD21-js, TD33a, TD33b
	EventText string `json:"eventText,omitzero"`
	// TD33a, TD33b
	EventUuid string `json:"eventUuid,omitzero"`
	// TD21-js, TD33a, TD33b
	FormatCode string `json:"formatCode,omitzero"`
	// TD21-js, TD33a, TD33b
	FormatOid string `json:"formatOid,omitzero"`
	// TD21-js, TD33a, TD33b
	FormatText string `json:"formatText,omitzero"`
	// TD33a, TD33b
	FormatUuid string `json:"formatUuid,omitzero"`
	// TD33a, TD33b
	Hash string `json:"hash,omitzero"`
	// TD33a, TD33b
	LegalAuthenticatorComp string `json:"legalAuthenticatorComp,omitzero"`
	// TD33a, TD33b
	MimeType string `json:"mimeType,omitzero"`
	// TD21-ClinicalDocument, TD21-js, TD33a, TD33b
	Name string `json:"name,omitzero"`
	// TD33c, TD33d
	NewStatus string `json:"newStatus,omitzero"`
	// TD33a, TD33b
	PatientUuid string `json:"patientUuid,omitzero"`
	// TD21-js, TD33a, TD33b
	PracticeCode string `json:"practiceCode,omitzero"`
	// TD21-js, TD33a, TD33b
	PracticeOid string `json:"practiceOid,omitzero"`
	// TD21-js, TD33a, TD33b
	PracticeText string `json:"practiceText,omitzero"`
	// TD33a, TD33b
	PracticeUuid string `json:"practiceUuid,omitzero"`
	// TD21-ClinicalDocument, TD21-js
	RelatedDocumentOid string `json:"relatedDocumentOid,omitzero"`
	// TD32, TD33a, TD33b
	RepositoryUniqueId string `json:"repositoryUniqueId,omitzero"`
	// TD33a, TD33b
	SectActivCode string `json:"sectActivCode,omitzero"`
	// TD33a, TD33b
	SectActivName string `json:"sectActivName,omitzero"`
	// TD33a, TD33b
	SectActivOid string `json:"sectActivOid,omitzero"`
	// TD33a, TD33b
	SectActivUuid string `json:"sectActivUuid,omitzero"`
	// TD21-ClinicalDocument, TD21-js, TD33a, TD33b
	ServiceStartTime19 string `json:"serviceStartTime19,omitzero"`
	// TD21-js
	ServiceStartTimeUtc14 string `json:"serviceStartTimeUtc14,omitzero"`
	// TD21-ClinicalDocument, TD21-js, TD33a, TD33b
	ServiceStopTime19 string `json:"serviceStopTime19,omitzero"`
	// TD21-js
	ServiceStopTimeUtc14 string `json:"serviceStopTimeUtc14,omitzero"`
	// TD33a, TD33b
	Size string `json:"size,omitzero"`
	// TD33a, TD33b
	SourcePatientId string `json:"sourcePatientId,omitzero"`
	// TD33a, TD33b, TD33c, TD33d
	StatusDocument string `json:"statusDocument,omitzero"`
	// TD21-ClinicalDocument, TD21-js, TD33a, TD33b
	TypeCode string `json:"typeCode,omitzero"`
	// TD21-ClinicalDocument, TD21-js, TD33a, TD33b
	TypeOid string `json:"typeOid,omitzero"`
	// TD21-ClinicalDocument, TD21-js, TD33a, TD33b
	TypeText string `json:"typeText,omitzero"`
	// TD33a, TD33b
	TypeUuid string `json:"typeUuid,omitzero"`
	// TD33a, TD33b
	VersionName string `json:"versionName,omitzero"`
	// TD33a, TD33b
	VersionNext string `json:"versionNext,omitzero"`
	// TD21-ClinicalDocument, TD21-js, TD33a, TD33b
	VisibilityCode string `json:"visibilityCode,omitzero"`
	// TD21-ClinicalDocument, TD21-js, TD33a, TD33b
	VisibilityOid string `json:"visibilityOid,omitzero"`
	// TD21-ClinicalDocument, TD21-js, TD33a, TD33b
	VisibilityText string `json:"visibilityText,omitzero"`
	// TD33a, TD33b
	VisibilityUuid string `json:"visibilityUuid,omitzero"`
}

// DmpAuthor : Section « Auteur du document»
type DmpAuthor struct {
	// TD21-js, TD33c, TD33d
	AuthorInstitutionComp string `json:"authorInstitutionComp,omitzero"`
	// TD21-ClinicalDocument
	AuthorOrganizationCode string `json:"authorOrganizationCode,omitzero"`
	// TD21-ClinicalDocument
	AuthorOrganizationName string `json:"authorOrganizationName,omitzero"`
	// TD21-ClinicalDocument
	AuthorOrganizationOid string `json:"authorOrganizationOid,omitzero"`
	// TD21-js, TD33c, TD33d
	AuthorPersonComp string `json:"authorPersonComp,omitzero"`
	// TD21-ClinicalDocument
	AuthorSpecialtyCode string `json:"authorSpecialtyCode,omitzero"`
	// TD21-js, TD33c, TD33d
	AuthorSpecialtyComp string `json:"authorSpecialtyComp,omitzero"`
	// TD21-ClinicalDocument
	AuthorSpecialtyOid string `json:"authorSpecialtyOid,omitzero"`
	// TD21-ClinicalDocument
	AuthorSpecialtyText string `json:"authorSpecialtyText,omitzero"`
	// TD21-ClinicalDocument
	Civilite string `json:"civilite,omitzero"`
	// TD21-ClinicalDocument
	IdNat string `json:"idNat,omitzero"`
	// TD21-ClinicalDocument
	Nom string `json:"nom,omitzero"`
	// TD21-ClinicalDocument
	Prenom string `json:"prenom,omitzero"`
}

// DmpCustodian : Section « Propriétaire »
type DmpCustodian struct {
	// Code de l'établissement, TD21-ClinicalDocument
	OrganizationCode string `json:"organizationCode,omitzero"`
	// Nom de l'établissement, TD21-ClinicalDocument
	OrganizationName string `json:"organizationName,omitzero"`
	// OID qualifiant l'établissement, TD21-ClinicalDocument
	OrganizationOid string `json:"organizationOid,omitzero"`
}

// DmpAuthenticator : Section « Signataire »
type DmpAuthenticator struct {
	// TD21-ClinicalDocument
	Civilite string `json:"civilite,omitzero"`
	// TD21-ClinicalDocument
	IdNat string `json:"idNat,omitzero"`
	// TD21-js
	LegalAuthenticatorComp string `json:"legalAuthenticatorComp,omitzero"`
	// TD21-ClinicalDocument
	Nom string `json:"nom,omitzero"`
	// TD21-ClinicalDocument
	Prenom string `json:"prenom,omitzero"`
}

// DmpSoin : Section « soin »
type DmpSoin struct {
	// TD21-ClinicalDocument
	Code string `json:"code,omitzero"`
	// TD21-ClinicalDocument
	Date string `json:"date,omitzero"`
	// TD21-ClinicalDocument
	Name string `json:"name,omitzero"`
	// TD21-ClinicalDocument
	OID string `json:"oid,omitzero"`
}

// DmpLot : Section « lot »
type DmpLot struct {
	// TD21-js, TD33a, TD33b, TD33c, TD33d
	ContentTypeCode string `json:"contentTypeCode,omitzero"`
	// TD21-js, TD33a, TD33b, TD33c, TD33d
	ContentTypeOid string `json:"contentTypeOid,omitzero"`
	// TD21-js, TD33a, TD33b, TD33c, TD33d
	ContentTypeText string `json:"contentTypeText,omitzero"`
	// TD21-js
	Description string `json:"description,omitzero"`
	// TD21-js, TD33a, TD33b, TD33c, TD33d
	ID string `json:"id,omitzero"`
	// TD21-js, TD21-lot-multipart, TD33a, TD33b, TD33c, TD33d
	LotOid string `json:"lotOid,omitzero"`
	// TD31b
	LotOidUuid string `json:"lotOidUuid,omitzero"`
	// TD21-js
	Multipart string `json:"multipart,omitzero"`
	// TD21-lot-multipart
	MultipartEnvelop string `json:"multipartEnvelop,omitzero"`
	// TD21-js, TD33a, TD33b, TD33c, TD33d
	Name string `json:"name,omitzero"`
}

// DmpSign : Section « sign »
type DmpSign struct {
	// TD21-lot-multipart
	Content string `json:"content,omitzero"`
	// TD21-js
	Content64 string `json:"content64,omitzero"`
	// TD21-js, TD21-lot-multipart
	SignFilename string `json:"signFilename,omitzero"`
	// TD21-js
	SignId string `json:"signId,omitzero"`
	// TD21-js
	SignOid string `json:"signOid,omitzero"`
}

// DmpFind : Section « find »
type DmpFind struct {
	// TD31
	ConfidentialityCode string `json:"confidentialityCode,omitzero"`
	// TD90a-js
	DocLotUuidList string `json:"docLotUuidList,omitzero"`
	// TD31c-js
	DocOidList string `json:"docOidList,omitzero"`
	// TD31c-js
	DocUuidList string `json:"docUuidList,omitzero"`
	// TD31
	EntryServiceStartTimeFrom string `json:"entryServiceStartTimeFrom,omitzero"`
	// TD31
	EntryServiceStartTimeTo string `json:"entryServiceStartTimeTo,omitzero"`
	// TD31
	EntryServiceStopTimeTo string `json:"entryServiceStopTimeTo,omitzero"`
	// TD31, TD31a
	EntryStatusList string `json:"entryStatusList,omitzero"`
	// TD31
	EntryTypeCodeList string `json:"entryTypeCodeList,omitzero"`
	// TD31c-js
	ReturnType string `json:"returnType,omitzero"`
	// TD31a
	SubmissionTimeFromUtc14 string `json:"submissionTimeFromUtc14,omitzero"`
	// TD31a
	SubmissionTimeToUtc14 string `json:"submissionTimeToUtc14,omitzero"`
}
