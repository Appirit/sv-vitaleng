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
	_, err := Parse(strings.NewReader(pdt(`{"1.1":{"title":"x","values":{"1":"a","01":"b"}}}`)))
	if err == nil {
		t.Error("codes 1 et 01 distincts acceptés")
	}
}

func TestAlias(t *testing.T) {
	d := store.Get(Key(3431, 3))
	if d == nil || d.Name != CodeJustificationExonerationTM {
		t.Fatalf("3431.3 ne renvoie pas vers 1820.2 : %v", d)
	}
	want, _ := store.Label(CodeJustificationExonerationTM, "4")
	if got, ok := store.Label(Key(3431, 3), "4"); !ok || got != want {
		t.Errorf("Label(3431.3, 4) = %q, %v ; attendu %q", got, ok, want)
	}
	if got := store.Title(Key(1870, 7)); got != "Code conventionnel de l'exécutant" {
		t.Errorf("Title(1870.7) = %q", got)
	}
	if got := store.Title("1120.7/infirmier"); !strings.HasPrefix(got, "Code zone tarifaire") {
		t.Errorf("Title(1120.7/infirmier) = %q", got)
	}
	if n := len(store.Get(TopCompatibiliteDent).Aliases); n != 15 {
		t.Errorf("3301.2 : %d alias, attendu 15 (dents 2 à 16)", n)
	}
}

func TestParseRejectsBadAlias(t *testing.T) {
	for _, js := range []string{
		pdt(`{"1.1":{"title":"x","values":{"1":"a"}},"2.1":{"alias":"9.9"}}`),
		pdt(`{"1.1":{"title":"x","values":{"1":"a"}},"2.1":{"alias":"1.1"},"3.1":{"alias":"2.1"}}`),
		pdt(`{"1.1":{"title":"x","values":{"1":"a"}},"2.1":{"alias":"1.1","values":{"1":"b"}}}`),
		`{}`,
		pdt(`{"code":{"title":"x","values":{"1":"a"}}}`),
	} {
		if _, err := Parse(strings.NewReader(js)); err == nil {
			t.Errorf("accepté : %s", js)
		}
	}
}

// pdt construit un fichier minimal dont la section pdtData contient champs ;
// pdtGroups décrit les groupes 1 à 9, champ 1, au format CA.
func pdt(champs string) string {
	var g []string
	for i := 1; i <= 9; i++ {
		g = append(g, fmt.Sprintf(`"%d":{"title":"g","fields":{"1":["c","1 1 CA O"]}}`, i))
	}
	return `{"pdtData":{"champs":` + champs + `},"pdtGroups":{"groups":{` + strings.Join(g, ",") + `}}}`
}

func TestGroup(t *testing.T) {
	g := store.Group(101)
	if g == nil || g.Title != "Données Assuré" || len(g.Fields()) != 14 {
		t.Fatalf("groupe 101 : %+v", g)
	}
	f := g.Field(8)
	if f.Title != "N° national d'immatriculation : NIR" || f.Min != 13 || f.Max != 13 || f.Type != TypeCA || !f.Required {
		t.Errorf("101.8 = %+v", f)
	}
	if f := store.Field(101, 3); f.Type != TypeCD || f.Required {
		t.Errorf("101.3 = %+v", f)
	}
	if f := store.Field(150, 2); f.Max != Unbounded {
		t.Errorf("150.2 : max %d, attendu non borné", f.Max)
	}
	if store.Field(101, 15) != nil || store.Field(99999, 1) != nil {
		t.Error("champ inexistant trouvé")
	}
	if g.Fields()[0].Key != "1" || g.Fields()[13].Key != "14" {
		t.Error("ordre des champs non conservé")
	}
}

// Les champs répétés « a+bn » se résolvent pour chaque exemplaire.
func TestGroupRepeated(t *testing.T) {
	cases := []struct {
		group, field int
		want         string
	}{
		{61, 6, "Nom du logiciel Lecteur n"},
		{61, 10, "Nom du logiciel Lecteur n"},
		{61, 9, "Checksum logiciel Lecteur n"},
		{3000, 2, "Code de l'acte n° n"},
		{3000, 500, "Code de l'acte n° n"},
		{3760, 7, "Libellé du paramètre n"},
		{3790, 2, "Tops affichage et modification"},
		{2200, 17, "N° de la dent 16"},
	}
	for _, c := range cases {
		f := store.Field(c.group, c.field)
		if f == nil || f.Title != c.want {
			t.Errorf("Field(%d, %d) = %+v ; attendu %q", c.group, c.field, f, c.want)
		}
	}
	if store.Field(61, 5).Title != "Nombre de logiciels du lecteur = N (0<N<10)" {
		t.Error("61.5 masqué par un champ répété")
	}
}

func TestParseRejectsBadGroups(t *testing.T) {
	ok := `{"1.1":{"title":"x","values":{"1":"a"}}}`
	for _, g := range []string{
		`"1":{"title":"g","fields":{"1":["c","1 1 XX O"]}}`,
		`"1":{"title":"g","fields":{"1":["c","2 1 CA O"]}}`,
		`"1":{"title":"g","fields":{"1":["c","1 1 CD O"]}}`,
		`"1":{"title":"g","fields":{"x":["c","1 1 CA O"]}}`,
		`"1":{"title":"g","fields":{"1":["c"]}}`,
		`"1":{"title":"g","fields":{}}`,
		`"2":{"title":"g","fields":{"1":["c","1 1 CA O"]}}`, // 1.1 sans groupe 1
	} {
		js := `{"pdtData":{"champs":` + ok + `},"pdtGroups":{"groups":{` + g + `}}}`
		if _, err := Parse(strings.NewReader(js)); err == nil {
			t.Errorf("accepté : %s", g)
		}
	}
	if _, err := Parse(strings.NewReader(`{"pdtData":{"champs":` + ok + `}}`)); err == nil {
		t.Error("fichier sans pdtGroups accepté")
	}
}

func TestErrSsv(t *testing.T) {
	want := "Le chargement d’une DRE est impossible avec un lecteur de version 1.31."
	for _, code := range []string{"C300", "c300", "0xC300", "0XC300"} {
		text, ok := store.ErrSsv(code)
		if !ok || text != want {
			t.Errorf("ErrSsv(%q) = %q, %v", code, text, ok)
		}
	}
	if text, ok := store.ErrSsvCode(0xF001); !ok || text == "" {
		t.Errorf("ErrSsvCode(0xF001) = %q, %v", text, ok)
	}
	// Une plage est publiée sous son premier code.
	for _, code := range []string{"E001", "B001", "C301", "F610", "F901", "FD01", "FE01", "FFF0"} {
		if _, ok := store.ErrSsv(code); !ok {
			t.Errorf("code %s absent", code)
		}
	}
	if _, ok := store.ErrSsv("E002"); ok {
		t.Error("E002 ne doit pas être publié (plage E001–E0FF)")
	}
}

func TestParseRejectsBadErrSsv(t *testing.T) {
	champs := `{"1.1":{"title":"x","values":{"1":"a"}}}`
	for _, errSsv := range []string{
		`{"c300":"x"}`,   // minuscules
		`{"C30":"x"}`,    // 3 chiffres
		`{"0xC300":"x"}`, // préfixe
		`{"G300":"x"}`,   // non hexadécimal
		`{"C300":" "}`,   // texte vide
	} {
		doc := strings.Replace(pdt(champs), `{"pdtData":{`, `{"pdtData":{"errSsv":`+errSsv+`,`, 1)
		if _, err := Parse(strings.NewReader(doc)); err == nil {
			t.Errorf("errSsv %s accepté", errSsv)
		}
	}
}
