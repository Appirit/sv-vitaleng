package dico

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

var store *Store

// Les tests, comme les exemples, se placent dans ./testdata du projet.
func TestMain(m *testing.M) {
	if err := os.Chdir("../../testdata"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	s, err := Load(DefaultPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	store = s
	os.Exit(m.Run())
}

var allNames = []Name{
	Application, CadreRemboursement, CategorieCartePS, CodeAccordEntentePrealable,
	CodeAgrement, CodeAiguillageSTS, CodeApplication, CodeCivilite,
	CodeComplementPrestation, CodeConventionnel, CodePresentationCarnetMedical,
	CodeDiagnosticCompatibilite, CodeDeclarationMedecinTraitant, CodeGestion,
	CodeJustificationExonerationTM, CodeNormeEchange, CodeRegime,
	CodeRemboursementExceptionnel, CodeServiceAMOBeneficiaire, CodeServiceAMOFamille,
	CodeSpecialite, CodeZoneIK, ConditionExercice, ConditionnementDeconditionne,
	DecisionAvanceFrais, DisciplinePrestation, EnteteSujetMessageDRE,
	EnteteSujetMessageFSE, FamillePS, HabilitationSignerLot, HabilitationSignerFacture,
	IdentifiantModuleSTS, IndicateurSignature, IndicateurSubstitution,
	IndicateurTraitementAMC, IndicateurTraitementMutuelle, IndicateurMedicamentDelivre,
	IndicateurRegimeAlsaceMoselle, LieuExecution, ModePrescription, ModeTraitement,
	ModeExercice, MotifExonerationActe, NatureAssurance, NaturePieceJustificativeAMO,
	NatureOperation, NiveauErreur, OptionCoordination, OriginePrescription,
	QualificatifDepense, Qualite, RangNaissance, RangLot, SecteurActivite,
	SyntaxeUtilisee, TopCentreSante, TopCMU, TopCompatibiliteActeCCAM,
	TopCompatibiliteDent, TopDeconditionnement, TopDispositifPrevention,
	TopExonerationAutresActes, TopMedecinReferent, TopsAffichageModification,
	TypeContexteFacturation, TypeAssociation, TypeCarteLecteur, TypeCartePS,
	TypeCarteVitale, TypeCodeCIP, TypeContrat, TypeFlux, TypeServicesAssocies,
	TypeIdentificationPorteur, TypeIdentificationNationale,
	TypeIdentificationStructure, TypeEmetteurFichier, TypeEmetteurLot,
	TypeFonctionnelTLA, TypePrestation,
	ZoneTarifairePrescripteur, ZoneTarifaireAuxiliaire, ZoneTarifaireDentiste,
	ZoneTarifaireInfirmier, ZoneTarifaireSageFemme, ZoneTarifaireLaboratoire,
	ZoneTarifaireBiologiste, ZoneTarifairePharmacien,
}

// Chaque constante a son dictionnaire, et chaque dictionnaire sa constante.
func TestNamesMatchJSON(t *testing.T) {
	s := store
	known := map[Name]bool{}
	for _, n := range allNames {
		known[n] = true
		d := s.Get(n)
		if d == nil {
			t.Errorf("%s : absent du JSON", n)
			continue
		}
		if d.Title == "" || len(d.Codes()) == 0 {
			t.Errorf("%s : titre ou valeurs manquants", n)
		}
	}
	for _, n := range s.Names() {
		if !known[n] {
			t.Errorf("%s : pas de constante", n)
		}
	}
}

func TestLabel(t *testing.T) {
	cases := []struct {
		name Name
		code string
		want string
	}{
		{CodeCivilite, "13", "Docteur"},
		{CodeCivilite, "1", "Adjudant"},
		{CodeSpecialite, "01", "Médecine générale"},
		{ModeExercice, "4", "Remplaçant"},
		{CodeConventionnel, "1", "Conventionné"},
		{Qualite, "0", "Assuré"},
		{CodeGestion, "A1", "Salariés assurés obligatoires"},
		{CodeGestion, "10", "Régime général"},
		{CodeRemboursementExceptionnel, "", "Acte non remboursable selon circonstances"},
		{TypeContrat, "42", "Autres cas : transmission directe à l'AMO"},
		{EnteteSujetMessageFSE, "SV140800", "Flux élaboré par PDT 1.40 ayant intégré l'addendum 8"},
	}
	for _, c := range cases {
		got, ok := store.Label(c.name, c.code)
		if !ok || got != c.want {
			t.Errorf("Label(%s, %q) = %q, %v ; attendu %q", c.name, c.code, got, ok, c.want)
		}
	}
}

func TestLabelUnknown(t *testing.T) {
	if l, ok := store.Label(CodeCivilite, "99"); ok {
		t.Errorf("code inconnu traduit en %q", l)
	}
	if _, ok := store.Label("inexistant", "1"); ok {
		t.Error("dictionnaire inconnu accepté")
	}
}

func TestZoneTarifaire(t *testing.T) {
	cases := []struct {
		spe, zone int
		want      string
	}{
		{1, 50, "Zone B - Lyon, Marseille"},
		{24, 50, "Zone B - Agglomération +100.000 hab"},
		{21, 50, "Zone B - Autres départements et localités"},
		{50, 40, "Non conventionné"},
	}
	for _, c := range cases {
		got, ok := store.LabelZoneTarifaire(c.spe, c.zone)
		if !ok || got != c.want {
			t.Errorf("LabelZoneTarifaire(%d, %d) = %q, %v ; attendu %q", c.spe, c.zone, got, ok, c.want)
		}
	}
}

func TestParseRejectsAmbiguousCodes(t *testing.T) {
	_, err := Parse(strings.NewReader(`{"dictionaries":{"x":{"title":"x","values":{"1":"a","01":"b"}}}}`))
	if err == nil {
		t.Error("codes 1 et 01 distincts acceptés")
	}
}
